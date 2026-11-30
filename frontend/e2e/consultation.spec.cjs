const { expect, test } = require('@playwright/test')

async function expectConsultationResponse(page, dialog, question) {
  await dialog.getByLabel('Ваш вопрос').fill(question)
  const response = page.waitForResponse(response =>
    new URL(response.url()).pathname === '/api/consultation' && response.request().method() === 'POST',
  )
  await dialog.getByRole('button', { name: 'Отправить' }).click()
  expect((await response).status(), question).toBe(200)
}

test('чат сохраняет ответ при сворачивании и переходе к источнику', async ({ page, isMobile }) => {
  await page.goto(process.env.CABINET_TEST_URL ?? 'https://localhost:8443')
  const launcher = page.getByRole('button', { name: 'Консультант' })
  const dialog = page.getByRole('dialog', { name: 'Консультант' })
  await expect(dialog).toHaveCount(0)
  await launcher.click()
  const question = dialog.getByLabel('Ваш вопрос')
  await expect(question).toBeFocused()
  if (isMobile) {
    await expect(dialog).toHaveAttribute('aria-modal', 'true')
    expect((await dialog.boundingBox()).width).toBe(page.viewportSize().width)
    await dialog.getByRole('button', { name: 'Свернуть' }).focus()
    await page.keyboard.press('Shift+Tab')
    await expect(question).toBeFocused()
  } else {
    await dialog.getByRole('button', { name: 'Развернуть' }).click()
    await expect(question).toBeFocused()
  }
  await question.fill('Как отменить подписку?')
  await dialog.getByRole('button', { name: 'Отправить' }).click()
  const source = dialog.getByRole('link', { name: 'Отказ и отмена' })
  await expect(source).toBeVisible()
  await source.click()
  await expect(page).toHaveURL(/\/terms#cancellation$/)
  await expect(dialog).toHaveCount(0)
  await expect(page.locator('#cancellation')).toBeInViewport()
  await expect(launcher).toBeFocused()
  await launcher.press('Enter')
  await expect(source).toBeVisible()
  await dialog.getByRole('button', { name: 'Свернуть' }).click()
  await expect(dialog).toHaveCount(0)
  await expect(launcher).toBeFocused()
})

test('чат сравнивает тарифы по объёму услуг из уточнения', async ({ page }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  await page.goto(new URL('/calculator', base).href)
  await page.getByRole('button', { name: 'Консультант' }).click()
  const dialog = page.getByRole('dialog', { name: 'Консультант' })
  const question = dialog.getByLabel('Ваш вопрос')
  const ask = async text => {
    await question.fill(text)
    await dialog.getByRole('button', { name: 'Отправить' }).click()
  }
  await ask('Где моя посылка?')
  await expect(dialog.getByText(/Я помогаю с приложением/)).toBeVisible()
  await ask('Как долго действуют баллы?')
  await expect(dialog.getByText(/шесть календарных месяцев/)).toBeVisible()
  await expect(dialog.getByRole('link', { name: 'Правила начисления и списания баллов' })).toBeVisible()
  await ask('Какую выгоду дают посылки?')
  await expect(dialog.getByText('Сколько отправлений у вас за месяц?')).toBeVisible()
  await ask('5')
  const result = dialog.getByText(/Сравнение за месяц/)
  await expect(result).toContainText(/демодопущения.*Старт.*29,00.*Премиум.*99,00.*Семья.*169,00/s)
  const csrf = await page.request.get(new URL('/api/auth/csrf', base).href)
  expect(csrf.status()).toBe(200)
  const { token } = await csrf.json()
  const readEstimate = async () => {
    const estimate = await page.request.post(new URL('/api/economy/calculate', base).href, {
      headers: { 'X-CSRF-Token': token, Connection: 'close' },
      data: { mode: 'b2c', seats: 1, operations: [{ service: 'shipping', quantity: 5, price_kopecks: 50000 }] },
      timeout: 5000,
    })
    expect(estimate.status()).toBe(200)
    return estimate.json()
  }
  const { items } = await readEstimate().catch(error => {
    // CI can lose the response body after the headers arrive. Repeat only this calculation.
    if (!/^apiRequestContext\.post: aborted\b/m.test(error.message)) throw error
    console.warn('Retrying comparison calculation after the response was aborted.')
    return readEstimate()
  })
  expect(items).toHaveLength(2)
  const tariffNames = { start: 'Старт', premium: 'Премиум' }
  for (const tariff of items) {
    const absolute = Math.abs(tariff.net_savings_kopecks)
    const formatted = `${tariff.net_savings_kopecks < 0 ? '−' : ''}${Math.trunc(absolute / 100)},${String(absolute % 100).padStart(2, '0')} ₽`
    await expect(result).toContainText(`${tariffNames[tariff.code]} — подписка`)
    await expect(result).toContainText(`итог после оплаты ${formatted}`)
  }
})

test('чат вежливо отклоняет посторонний вопрос', async ({ page }) => {
  await page.goto(process.env.CABINET_TEST_URL ?? 'https://localhost:8443')
  await page.getByRole('button', { name: 'Консультант' }).click()
  const dialog = page.getByRole('dialog', { name: 'Консультант' })
  await dialog.getByLabel('Ваш вопрос').fill('Сколько стоит телефон?')
  await dialog.getByRole('button', { name: 'Отправить' }).click()
  await expect(dialog.getByText(/Я помогаю с приложением «Почта Премиум»/)).toBeVisible({ timeout: 10_000 })
})

test('чат учитывает год и объёмы из следующего сообщения', async ({ page }) => {
  await page.goto(process.env.CABINET_TEST_URL ?? 'https://localhost:8443')
  await page.getByRole('button', { name: 'Консультант' }).click()
  const dialog = page.getByRole('dialog', { name: 'Консультант' })
  const question = dialog.getByLabel('Ваш вопрос')
  const send = dialog.getByRole('button', { name: 'Отправить' })
  await question.fill('Посчитай сколько будет стоить подписка Премиум на год и насколько это мне выгодго')
  await send.click()
  await expect(dialog.getByText(/1188,00 ₽ за 12 месяцев/)).toContainText('укажите обычный объём услуг за месяц')
  await question.fill('5 посылок и 2 вызова курьера')
  await send.click()
  await expect(dialog.getByText(/подписка 1188,00 ₽ за год/)).toContainText('Прогноз при одинаковом объёме услуг каждый месяц')
})

test('чат показывает различия выбранных тарифов', async ({ page }) => {
  await page.goto(process.env.CABINET_TEST_URL ?? 'https://localhost:8443')
  await page.getByRole('button', { name: 'Консультант' }).click()
  const dialog = page.getByRole('dialog', { name: 'Консультант' })
  await dialog.getByLabel('Ваш вопрос').fill('Чем Премиум отличается от Семьи?')
  await dialog.getByRole('button', { name: 'Отправить' }).click()
  const comparison = dialog.getByText(/«Премиум» — 99,00 ₽ в месяц/)
  await expect(comparison).toContainText('«Семья» — 169,00 ₽ в месяц')
  await expect(comparison).toContainText(/3 из 4 категорий/i)
  await expect(dialog.getByRole('link', { name: 'Тарифы и льготы' })).toHaveAttribute('href', '/#plans-title')
})

test('годовая цена сохраняет выбранные тарифы', async ({ page }) => {
  await page.goto(process.env.CABINET_TEST_URL ?? 'https://localhost:8443')
  await page.getByRole('button', { name: 'Консультант' }).click()
  const dialog = page.getByRole('dialog', { name: 'Консультант' })
  for (const [question, expected] of [
    ['Сколько стоят тарифы Старт и Премиум?', /Старт — 29,00.*Премиум — 99,00/s],
    ['А за год?', /Старт — 348,00.*Премиум — 1188,00/s],
  ]) {
    await expectConsultationResponse(page, dialog, question)
    await expect(dialog.getByText(expected)).toBeVisible({ timeout: 12000 })
    await expect(dialog.getByText(/Семья —/)).toHaveCount(0)
  }
})

test('чат называет категории Премиума и открывает их на странице тарифа', async ({ page }) => {
  await page.goto(process.env.CABINET_TEST_URL ?? 'https://localhost:8443')
  await page.getByRole('button', { name: 'Консультант' }).click()
  const dialog = page.getByRole('dialog', { name: 'Консультант' })
  const names = ['Отправления и упаковка', 'Получение и хранение', 'Курьер и доставка', 'Защита и возвраты']
  const questions = [
    'Расскажи про категори на выбор из подписки Премиум',
    'Какие категории можно выбрать в подписке Премиум?',
  ]
  for (const [index, question] of questions.entries()) {
    await expectConsultationResponse(page, dialog, question)
    const reply = dialog.getByText('В тарифе «Премиум» можно выбрать до 2 из 4 категорий.', { exact: false }).nth(index)
    for (const name of names) await expect(reply).toContainText(name)
    await expect(reply).toContainText('Условия демонстрационные.')
  }
  const links = dialog.getByRole('link')
  await expect(links).toHaveCount(2)
  await expect(links.last()).toHaveAttribute('href', '/plans/premium#tariff-categories')
  await links.last().click()
  await expect(page.getByRole('heading', { name: 'Доступные категории и бонусы' })).toBeInViewport()
})

test('гость переходит из ответа в семейный доступ после входа', async ({ page }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  const csrf = await page.request.get(new URL('/api/auth/csrf', base).href)
  const { token, consentVersion } = await csrf.json()
  const email = `source-${require('node:crypto').randomUUID()}@example.com`
  const password = 'fixture-cabinet-password'
  const registration = await page.request.post(new URL('/api/auth/register', base).href, {
    headers: { 'X-CSRF-Token': token }, data: { email, password, personalDataConsent: true, consentVersion },
  })
  expect(registration.status()).toBe(201)
  await page.goto(base)
  await page.getByRole('button', { name: 'Консультант' }).click()
  const dialog = page.getByRole('dialog', { name: 'Консультант' })
  await expectConsultationResponse(page, dialog, 'Как пригласить родственника?')
  await dialog.getByRole('link', { name: 'Семейный доступ' }).click()
  await page.getByLabel('E-mail', { exact: true }).fill(email)
  await page.getByLabel('Пароль', { exact: true }).fill(password)
  await page.getByRole('button', { name: 'Войти', exact: true }).click()
  await expect(page.getByRole('tab', { name: 'Семейный доступ' })).toHaveAttribute('aria-selected', 'true')
})
