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

test('нулевой объём операций скрывает ссылки на подключение', async ({ page }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  await page.goto(new URL('/calculator/versioned', base).href)
  await page.getByRole('button', { name: 'Рассчитать', exact: true }).click()
  const results = page.getByRole('region', { name: 'Прогноз выгоды' })
  await expect(results.getByText('При этих условиях подписка не окупается.')).toBeVisible()
  await expect(results.getByRole('link')).toHaveCount(0)
})

test('публичный калькулятор отображает расчёт, выбор тарифа и предзапись', async ({ page }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  await page.goto(base)
  await page.getByRole('link', { name: 'Рассчитать выгоду' }).click()

  const calculator = page.getByRole('main', { name: 'Калькулятор выгоды' })
  await expect(calculator.getByText('Отправление посылки')).toBeVisible()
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
