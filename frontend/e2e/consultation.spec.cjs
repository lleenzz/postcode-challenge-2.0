const { expect, test } = require('@playwright/test')

async function expectConsultationResponse(page, dialog, question) {
  await dialog.getByLabel('Ваш вопрос').fill(question)
  const response = page.waitForResponse(response =>
    new URL(response.url()).pathname === '/api/consultation' && response.request().method() === 'POST',
  )
  await dialog.getByRole('button', { name: 'Отправить' }).click()
  expect((await response).status(), question).toBe(200)
}

test('чат переносит отправленный вопрос в диалог и возвращает черновик при ошибке', async ({ page }) => {
  const text = 'Как отменить подписку?'
  let releaseResponse
  const responseGate = new Promise(resolve => { releaseResponse = resolve })
  await page.route('**/api/consultation', async route => {
    await responseGate
    await route.fulfill({ status: 503 })
  }, { times: 1 })

  await page.goto(process.env.CABINET_TEST_URL ?? 'https://localhost:8443')
  await page.getByRole('button', { name: 'Консультант' }).click()
  const dialog = page.getByRole('dialog', { name: 'Консультант' })
  const input = dialog.getByLabel('Ваш вопрос')
  const sentQuestion = dialog.getByRole('log').locator('.consultation-message--user')
  const send = dialog.getByRole('button', { name: 'Отправить' })
  try {
    await input.fill(text)
    await input.press('Enter')
    await expect(input).toHaveValue('')
    await expect(sentQuestion).toHaveText(text)
    await expect(dialog.getByRole('status')).toHaveText('Ищем ответ…')
    await expect(send).toBeDisabled()
  } finally {
    releaseResponse()
  }
  await expect(dialog.getByRole('alert')).toHaveText('Не удалось получить ответ. Попробуйте ещё раз.')
  await expect(input).toHaveValue(text)
  await expect(sentQuestion).toHaveCount(0)
  await send.click()
  await expect(dialog.getByRole('link', { name: 'Отказ и отмена' })).toBeVisible()
  await expect(sentQuestion).toHaveCount(1)
  await expect(input).toHaveValue('')
})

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
    const estimate = await page.request.post(new URL('/api/demand/calc/subscription', base).href, {
      headers: { 'X-CSRF-Token': token, Connection: 'close' },
      data: { audience: 'b2c', seats: 1, quantities: { shipping: 5 } },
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
  expect(items.length).toBeGreaterThan(1)
  for (const tariff of items) {
    const absolute = Math.abs(tariff.net_savings_kopecks)
    const formatted = `${tariff.net_savings_kopecks < 0 ? '−' : ''}${Math.trunc(absolute / 100)},${String(absolute % 100).padStart(2, '0')} ₽`
    await expect(result).toContainText(`${tariff.name} — подписка`)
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

test('чат показывает оба правила использования баллов с одной ссылкой', async ({ page }) => {
  await page.goto(process.env.CABINET_TEST_URL ?? 'https://localhost:8443')
  await page.getByRole('button', { name: 'Консультант' }).click()
  const dialog = page.getByRole('dialog', { name: 'Консультант' })
  await expectConsultationResponse(page, dialog, 'Как долго действуют новые баллы и какую часть покупки можно ими оплатить?')
  const answer = dialog.locator('.consultation-turn .consultation-message--answer')
  await expect(answer).toContainText('шесть календарных месяцев')
  await expect(answer).toContainText('до 30% стоимости')
  await expect(answer.getByRole('link')).toHaveAttribute('href', '/terms#points-rules')
})

test('чат сравнивает тарифы по отправкам и платным услугам при получении', async ({ page }) => {
  test.setTimeout(60_000)
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  await page.goto(base)
  await page.getByRole('button', { name: 'Консультант' }).click()
  const dialog = page.getByRole('dialog', { name: 'Консультант' })
  const csrf = await page.request.get(new URL('/api/auth/csrf', base).href)
  const { token } = await csrf.json()
  const cases = [
    ['Я отправляю 5 посылок и получаю 10 посылок в месяц. Какая подписка мне выгоднее?', { shipping: 5 }],
    ['В месяц получаю 10 посылок, отправляю 5 посылок и продлеваю хранение на 2 дня. Какой тариф выгоднее?',
      { shipping: 5, storage_extension: 2 }],
    ['Какая подписка выгоднее, если ежемесячно получаю 10 посылок, а отправляю 5 посылок?', { shipping: 5 }],
    ['5 отправок и 10 получений в месяц', { shipping: 5 }],
    ['В месяц получаю 13 отправлений, а отправляю 7. Какой тариф выгоднее?', { shipping: 7 }],
  ]
  for (const [index, [question, quantities]] of cases.entries()) {
    const expected = await page.request.post(new URL('/api/demand/calc/subscription', base).href, {
      headers: { 'X-CSRF-Token': token }, data: { audience: 'b2c', seats: 1, quantities },
    })
    expect(expected.ok()).toBeTruthy()
    const quote = await expected.json()
    await expectConsultationResponse(page, dialog, question)
    const answer = dialog.locator('.consultation-turn .consultation-message--answer').nth(index)
    await expect(answer).toContainText(`Отправление посылки — ${quantities.shipping}`)
    if (quantities.storage_extension) await expect(answer).toContainText('Продление хранения (дни) — 2')
    for (const item of quote.items) {
      const net = (item.net_savings_kopecks / 100).toFixed(2).replace('-', '−').replace('.', ',')
      await expect(answer).toContainText(new RegExp(`${item.name} — подписка [^\\n]+итог после оплаты ${net} ₽`))
    }
    const best = quote.items.find(item => item.code === quote.recommended_tariff)
    if (best) await expect(answer).toContainText(`Наибольшая чистая выгода у тарифа «${best.name}»`)
    else await expect(answer).toContainText('ни один тариф не даёт положительной экономии')
    await expect(answer.getByRole('link')).toHaveAttribute('href', '/calculator/versioned')
  }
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
