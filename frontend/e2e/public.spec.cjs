const { randomUUID } = require('node:crypto')
const { expect, test } = require('@playwright/test')

test('нулевой объём операций скрывает ссылки на подключение', async ({ page }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  await page.goto(new URL('/calculator/versioned', base).href)
  await page.getByRole('button', { name: 'Рассчитать', exact: true }).click()
  const results = page.getByRole('region', { name: 'Прогноз выгоды' })
  await expect(results.getByText('При этих условиях подписка не окупается.')).toBeVisible()
  await expect(results.getByRole('link')).toHaveCount(0)
})

test('расчёт выгоды, выбор тарифа и предзапись', async ({ page }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  await page.goto(base)
  await page.getByRole('link', { name: 'Рассчитать выгоду' }).click()

  const calculator = page.getByRole('region', { name: 'Калькулятор выгоды' })
  const quantity = calculator.getByRole('spinbutton').first()
  const quote = page.waitForResponse(response =>
    new URL(response.url()).pathname.endsWith('/demand/calc') &&
    response.request().method() === 'POST' &&
    Object.values(response.request().postDataJSON().quantities).includes(4) &&
    response.ok(),
  )
  await quantity.fill('4')
  await quote

  const results = calculator.getByRole('region', { name: 'Результаты расчёта' })
  const choice = results.getByRole('link', { name: /^Выбрать / }).first()
  await expect(choice).toBeVisible()
  const planName = (await choice.innerText()).replace(/^Выбрать /, '')
  await choice.click()

  const preorder = page.getByRole('region', { name: 'Оставить предзапись' })
  await expect(preorder.getByRole('button', { name: planName, exact: true })).toBeVisible()
  const personal = preorder.getByRole('checkbox', { name: /обработку персональных данных/ })
  const feedback = preorder.getByRole('checkbox', { name: /обратной связи/ })
  await expect(personal).not.toBeChecked()
  await expect(feedback).not.toBeChecked()
  await preorder.getByRole('textbox', { name: 'Email' }).fill(`preorder-${randomUUID()}@example.invalid`)
  await personal.check()
  await preorder.getByRole('button', { name: 'Отправить заявку' }).click()
  await expect(preorder.getByRole('status')).toHaveText('Заявка принята.')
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
  await expect(page.getByRole('heading', { name: 'Почта Премиум', exact: true })).toBeVisible()
})
