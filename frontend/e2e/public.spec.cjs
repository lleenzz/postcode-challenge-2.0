const { randomUUID } = require('node:crypto')
const { expect, test } = require('@playwright/test')

test('восстановление пароля с кодом из письма', async ({ page }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  const email = 'reset@example.com'
  const password = 'fixture-new-password'
  await page.route('**/api/auth/password-reset/request', async route => {
    expect(route.request().headers()['x-csrf-token']).toBeTruthy()
    expect(route.request().postDataJSON()).toEqual({ email })
    await route.fulfill({ status: 202 })
  })
  await page.route('**/api/auth/password-reset/confirm', async route => {
    const body = route.request().postDataJSON()
    expect(route.request().headers()['x-csrf-token']).toBeTruthy()
    expect(body).toEqual({ email, code: expect.stringMatching(/^[0-9]{6}$/), password })
    await route.fulfill({ status: body.code === '000123' ? 204 : 400 })
  })

  await page.goto(new URL('/auth/login?return=calculator', base).href)
  await page.getByLabel('E-mail').fill(email)
  await page.getByRole('link', { name: 'Забыли пароль?' }).click()
  await expect(page.getByLabel('E-mail')).toHaveValue(email)
  await page.getByRole('button', { name: 'Получить код' }).click()

  await expect(page.getByRole('heading', { name: 'Создайте новый пароль' })).toBeVisible()
  await page.getByLabel('Код из письма').fill('000124')
  await page.getByLabel('Новый пароль', { exact: true }).fill(password)
  await page.getByLabel('Подтвердите пароль').fill(password)
  await page.getByRole('button', { name: 'Сохранить пароль' }).click()
  await expect(page.getByRole('alert')).toContainText('Код неверный или истёк')

  await page.getByLabel('Код из письма').fill('000123')
  await page.getByRole('button', { name: 'Сохранить пароль' }).click()
  await expect(page).toHaveURL(/\/auth\/login\?return=calculator$/)
  await expect(page.getByRole('status')).toContainText('Пароль изменён')
  await expect(page.getByLabel('E-mail')).toHaveValue(email)
})

test('ссылка из письма восстанавливает пароль без ручного ввода кода', async ({ page }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  const email = 'reset@example.com'
  const password = 'fixture-new-password'
  await page.route('**/api/auth/password-reset/confirm', async route => {
    expect(route.request().headers()['x-csrf-token']).toBeTruthy()
    expect(route.request().postDataJSON()).toEqual({ email, code: '000123', password })
    await route.fulfill({ status: 204 })
  })
  await page.goto(new URL('/auth/reset-password#code=000123&email=reset%40example.com', base).href)
  await expect(page).toHaveURL(new URL('/auth/reset-password', base).href)
  await expect(page.getByLabel('E-mail')).toHaveCount(0)
  await expect(page.getByLabel('Код из письма')).toHaveCount(0)
  await page.getByLabel('Новый пароль', { exact: true }).fill(password)
  await page.getByLabel('Подтвердите пароль').fill(password)
  await page.getByRole('button', { name: 'Сохранить пароль' }).click()
  await expect(page.getByRole('status')).toContainText('Пароль изменён')
})

test('нулевой объём операций скрывает ссылки на подключение', async ({ page }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  await page.goto(new URL('/calculator/versioned', base).href)
  const results = page.getByRole('region', { name: 'Результаты расчёта' })
  await expect(results.getByText(/Укажите примерный объём почтовых услуг за месяц/)).toBeVisible()
  await expect(results.getByRole('link', { name: 'Подключить' })).toHaveCount(0)
})

test('калькулятор показывает динамическую подсказку и контрольные суммы', async ({ page }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  await page.goto(new URL('/calculator/versioned', base).href)
  const results = page.getByRole('region', { name: 'Результаты расчёта' })
  const shipment = page.getByRole('spinbutton', { name: 'Отправление посылки' })
  await shipment.fill('1')
  await expect(results.getByText(/тариф «Старт» сэкономит 6/)).toBeVisible()
  await page.getByRole('spinbutton', { name: 'Упаковка вместе с отправлением' }).fill('2')
  await expect(page.getByRole('alert')).toContainText('должно быть не больше')
  await shipment.fill('2')
  await page.getByRole('spinbutton', { name: 'Упаковка вместе с отправлением' }).fill('1')
  await page.getByRole('spinbutton', { name: 'Отметка «Осторожно»' }).fill('1')
  await expect(results.getByText(/Расходы без подписки: 1\s030/)).toBeVisible()
  await expect(results.getByText(/Наибольшая чистая экономия.*«Старт».*31/)).toBeVisible()

  await page.getByRole('tab', { name: /Для компании/ }).click()
  await shipment.fill('45')
  await page.getByRole('spinbutton', { name: 'Упаковка вместе с отправлением' }).fill('8')
  await page.getByRole('spinbutton', { name: 'Вызов курьера для подготовленной партии' }).fill('4')
  await expect(results.getByText(/Расходы без подписки: 25\s780/)).toBeVisible()
  await expect(results.getByText(/Наибольшая чистая экономия.*«Бизнес».*540/)).toBeVisible()
})

test('публичный калькулятор отображает расчёт, выбор тарифа и предзапись', async ({ page }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  await page.goto(base)
  await page.getByRole('link', { name: 'Рассчитать выгоду' }).click()

  const calculator = page.getByRole('main', { name: 'Калькулятор выгоды' })
  await expect(calculator.getByText('Отправление посылки')).toBeVisible()
  await calculator.getByRole('button', { name: 'Захожу редко' }).click()
  await expect(calculator.getByRole('region', { name: 'Результаты расчёта' })).toContainText('Старт')

  await page.goto(base)
  await page.getByRole('link', { name: 'Выбрать Премиум', exact: true }).click()
  const preorder = page.getByRole('region', { name: 'Оставить предзапись' })
  await expect(preorder.getByRole('button', { name: 'Премиум', exact: true })).toBeVisible()
  const personal = preorder.getByRole('checkbox', { name: /обработку персональных данных/ })
  const feedback = preorder.getByRole('checkbox', { name: /обратной связи/ })
  await expect(personal).not.toBeChecked()
  await expect(feedback).not.toBeChecked()
  await preorder.getByRole('textbox', { name: 'Email' }).fill(`preorder-${randomUUID()}@example.invalid`)
  await personal.check()
  await preorder.getByRole('button', { name: 'Оформить предзапись на 14 дней' }).click()
  await expect(preorder.getByRole('status').getByRole('heading', { name: 'Заявка принята' })).toBeVisible()
})

test('разделы условий и возврат со страницы 404', async ({ page }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  await page.goto(new URL('/terms', base).href)
  const navigation = page.getByRole('navigation', { name: 'Разделы условий' })
  await navigation.getByRole('link', { name: 'Отказ и отмена' }).click()
  await expect(page).toHaveURL(/\/terms#cancellation$/)
  await expect(page.getByRole('heading', { name: 'Отказ и отмена' })).toBeInViewport()

  await page.goto(new URL('/missing-page-for-test', base).href)
  await expect(page.getByRole('heading', { name: 'Страница не найдена' })).toBeVisible()
  await page.getByRole('link', { name: 'На главную' }).click()
  await expect(page).toHaveURL(new URL('/', base).href)
  await expect(page.getByRole('heading', { level: 1, name: /Сервис высшего разряда/ })).toBeVisible()
})
