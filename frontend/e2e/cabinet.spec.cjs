const { randomUUID } = require('node:crypto')
const { setTimeout: delay } = require('node:timers/promises')
const { expect, test } = require('@playwright/test')

test.use({ ignoreHTTPSErrors: true })

async function openCabinetSection(page, name) {
  const sidebar = page.getByRole('complementary', { name: /кабинет: навигация/ })
  const link = sidebar.getByRole('link', { name, exact: true })
  await link.click()
  await expect(link).toHaveAttribute('aria-current', 'page')
}

async function openCabinetTab(page, name) {
  const tab = page.getByRole('main', { name: /кабинет/ }).getByRole('tab', { name, exact: true })
  await tab.click()
  await expect(tab).toHaveAttribute('aria-selected', 'true')
}

async function chooseDropdownOption(page, current, option) {
  const main = page.getByRole('main', { name: /кабинет/ })
  await main.getByRole('button', { name: current, exact: true }).click()
  await main.getByRole('listbox').getByRole('option', { name: option, exact: true }).click()
}

async function openFamilyAccess(page) {
  await openCabinetSection(page, 'Подписка')
  await openCabinetTab(page, 'Семейный доступ')
}

async function openRegistration(page, base) {
  const url = new URL('/auth/register', base)
  let networkChanged = false
  const trackFailure = request => {
    if (['document', 'script'].includes(request.resourceType()) &&
        new URL(request.url()).origin === url.origin &&
        request.failure()?.errorText === 'net::ERR_NETWORK_CHANGED') {
      networkChanged = true
    }
  }
  const open = async () => {
    const response = await page.goto(url.href)
    expect(response?.ok(), `GET ${url.pathname}: HTTP ${response?.status()}`).toBe(true)
    await expect(page.getByLabel('E-mail', { exact: true })).toBeVisible()
  }
  page.on('requestfailed', trackFailure)
  try {
    await open()
  } catch (error) {
    if (!networkChanged && !String(error).includes('net::ERR_NETWORK_CHANGED')) throw error
    console.warn('Повторяем открытие формы регистрации после ERR_NETWORK_CHANGED.')
    await open()
  } finally {
    page.off('requestfailed', trackFailure)
  }
}

async function signup(target, base, email) {
  const password = 'fixture-cabinet-password'
  // These scenarios test business and family features after authentication.
  // The main cabinet scenario covers registration and login through the UI.
  const csrf = await target.request.get(new URL('/api/auth/csrf', base).href)
  expect(csrf.status(), 'HTTP-статус получения CSRF').toBe(200)
  const { token, consentVersion } = await csrf.json()
  const headers = { 'X-CSRF-Token': token }
  const credentials = { email, password }
  const registration = await target.request.post(new URL('/api/auth/register', base).href, {
    headers, data: { ...credentials, personalDataConsent: true, consentVersion },
  })
  expect(registration.status(), 'HTTP-статус создания тестового аккаунта').toBe(201)
  const login = await target.request.post(new URL('/api/auth/login', base).href, {
    headers, data: credentials,
  })
  expect(login.status(), 'HTTP-статус входа тестового аккаунта').toBe(204)
  await target.goto(new URL('/profile', base).href)
  await expect(target).toHaveURL(/\/profile(?:\/|$)/)
}

async function authenticatedRequest(page, base, path, data, method = 'POST') {
  const csrf = await page.request.get(new URL('/api/auth/csrf', base).href)
  expect(csrf.ok()).toBeTruthy()
  const response = await page.request.fetch(new URL(path, base).href, {
    method, data, headers: { 'X-CSRF-Token': (await csrf.json()).token },
  })
  expect(response.ok()).toBeTruthy()
  return response.status() === 204 ? undefined : response.json()
}

function consult(page, base, context, question, company_id, previous_topic) {
  return authenticatedRequest(page, base, '/api/consultation', { context, question, company_id, previous_topic })
}

test('регистрация, подключение, активация бонуса, пауза и отмена', async ({ page }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  const email = `cabinet-${randomUUID()}@example.com`
  const password = 'fixture-cabinet-password'
  await openRegistration(page, base)
  await page.getByLabel('E-mail', { exact: true }).fill(email)
  await page.getByLabel('Пароль', { exact: true }).fill(password)
  await page.getByLabel('Подтвердите пароль', { exact: true }).fill(password)
  await page.getByText('Я даю согласие на обработку моего email для создания аккаунта и входа в Почта Премиум.', { exact: true }).click()
  await expect(page.getByRole('checkbox', { name: /согласие на обработку/ })).toBeChecked()
  await page.getByRole('button', { name: 'Создать аккаунт' }).click()
  await expect(page).toHaveURL(/\/auth\/login/)
  await page.getByLabel('E-mail', { exact: true }).fill(email)
  await page.getByLabel('Пароль', { exact: true }).fill(password)
  await page.getByRole('button', { name: 'Войти', exact: true }).click()
  await expect(page).toHaveURL(/\/profile(?:\/|$)/)
  await openCabinetSection(page, 'Подписка')
  await page.getByRole('combobox', { name: 'Тариф', exact: true }).selectOption('standard')
  await page.getByRole('button', { name: 'Посмотреть условия' }).click()
  const proceed = page.getByRole('button', { name: 'Перейти к оплате' })
  await expect(proceed).toBeDisabled()
  await page.getByText('Принимаю цену, период списания и условия отмены.', { exact: true }).click()
  await expect(page.getByRole('checkbox', { name: /Принимаю цену/ })).toBeChecked()
  await proceed.click()
  await page.getByRole('button', { name: 'Подключить', exact: true }).click()
  await expect(page.getByRole('heading', { name: /Действует/ })).toBeVisible()
  await openCabinetSection(page, 'Выгода и кэшбэк')
  const available = page.getByRole('button', { name: 'Активировать', exact: true }).and(page.locator(':enabled')).first()
  await expect(available).toBeEnabled()
  const activation = page.waitForResponse(response => /\/bonuses\/\d+\/activate$/.test(response.url()) && response.request().method() === 'POST')
  await available.click()
  expect((await activation).ok()).toBeTruthy()
  await openCabinetSection(page, 'Обзор')
  await expect(page.getByRole('heading', { name: 'Моя выгода' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Остатки бонусов' })).toBeVisible()
  await page.getByRole('link', { name: 'Рассчитать прогноз выгоды' }).click()
  const calculator = page.getByRole('main', { name: 'Калькулятор выгоды' })
  const quote = page.waitForResponse(response =>
    new URL(response.url()).pathname === '/api/demand/calc/subscription' &&
    response.request().method() === 'POST' &&
    Object.values(response.request().postDataJSON().quantities).includes(4),
  )
  await calculator.getByRole('spinbutton', { name: 'Отправление посылки' }).fill('4')
  expect((await quote).ok()).toBeTruthy()
  await expect(calculator.getByRole('region', { name: 'Результаты расчёта' })
    .getByRole('link', { name: 'Подключить', exact: true }).first()).toBeVisible()
  await page.goBack()
  await openCabinetSection(page, 'История и платежи')
  await expect(page.getByText('Записей за выбранный период нет.', { exact: true })).toBeVisible()
  const usageExport = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Выгрузить CSV' }).click()
  expect((await usageExport).suggestedFilename()).toBe('usage.csv')
  await openCabinetSection(page, 'Подписка')
  for (const code of ['pro', 'standard']) {
    await page.getByRole('combobox', { name: 'Новый тариф', exact: true }).selectOption(code)
    await expect(page.getByText(code === 'pro' ? /К доплате сейчас/ : /Демонстрационный возврат/)).toBeVisible()
    const confirm = page.getByRole('button', { name: 'Подтвердить смену тарифа' })
    await expect(confirm).toBeDisabled()
    await page.getByText('Принимаю цену, период списания и условия отмены.', { exact: true }).click()
    const change = page.waitForResponse(response => response.url().endsWith('/subscription/plan') && response.request().method() === 'POST')
    await confirm.click()
    expect((await change).ok()).toBeTruthy()
    await expect(page.getByRole('combobox', { name: 'Новый тариф', exact: true })).toHaveValue('')
  }
  await page.getByRole('button', { name: 'Поставить на паузу' }).click()
  await page.getByRole('button', { name: 'Подтвердить', exact: true }).click()
  await expect(page.getByRole('heading', { name: /На паузе/ })).toBeVisible()
  await expect(page.getByText(/Автовозобновление/)).toBeVisible()
  await page.getByRole('button', { name: 'Возобновить', exact: true }).click()
  await page.getByRole('button', { name: 'Подтвердить', exact: true }).click()
  await expect(page.getByRole('heading', { name: /Действует/ })).toBeVisible()
  await page.getByRole('button', { name: 'Отменить подписку' }).click()
  await page.getByRole('button', { name: 'Подтвердить', exact: true }).click()
  await expect(page.getByRole('heading', { name: /Отменена/ })).toBeVisible()
  await expect(page.getByText(/Доступ до/)).toBeVisible()
  await expect(page.getByRole('combobox', { name: 'Тариф', exact: true })).toBeEnabled()
  const tariffs = page.getByRole('region', { name: 'Тарифы Почта Премиум' })
  const premium = tariffs.getByRole('article').filter({
    has: page.getByRole('heading', { name: 'Премиум', exact: true }),
  })
  await premium.getByRole('link', { name: 'Подключить', exact: true }).click()
  await expect(page.getByRole('checkbox', { name: /Подтверждаю цену/ })).toBeEnabled()
  await openCabinetSection(page, 'Выгода и кэшбэк')
  await openCabinetTab(page, 'Кэшбэк')
  await page.getByRole('button', { name: 'Рассчитать' }).click()
  await page.getByRole('button', { name: 'Оплатить заказ' }).click()
  await expect(page.getByText('Заказ оплачен.')).toBeVisible()
  await page.getByLabel('Услуга').selectOption('packaging')
  await page.getByText('Списать доступные баллы', { exact: true }).click()
  await expect(page.getByRole('checkbox', { name: 'Списать доступные баллы' })).toBeChecked()
  await page.getByRole('button', { name: 'Рассчитать' }).click()
  await expect(page.locator('.profile-cashback__quote-grid div').filter({ hasText: 'Списание' })).toContainText(/10,00/)
  await page.getByRole('button', { name: 'Оплатить заказ' }).click()
  const packaging = page.getByRole('listitem').filter({ has: page.getByText('Упаковка', { exact: true }) })
  await expect(packaging).toBeVisible()
  const order = (await packaging.innerText()).match(/№(\d+)/)[1]
  if (process.env.CABINET_TEST_LIVE_AI === '1') {
    const expiry = await consult(page, base, 'personal', 'Когда сгорят мои накопленные баллы?')
    expect(expiry.kind).toBe('answer')
    expect(expiry.text).toMatch(/Ближайшая дата сгорания баллов — \d{2}\.\d{2}\.\d{4}/)
    expect(expiry.sources).toContainEqual(expect.objectContaining({ url: '/profile/cashback' }))
    await delay(1_100)
  }
  const explanation = await consult(page, base, 'personal', `Заказ №${order}`)
  expect(explanation.text).toMatch(/Начислено.*списано 10,00/)
  expect(explanation.sources).toContainEqual(expect.objectContaining({ version: 'demo-v1', url: '/terms#points-rules' }))
  await openCabinetSection(page, 'Обзор')
  await expect(page.getByRole('listitem').filter({ hasText: 'Оплачено баллами' })).toContainText('10,00')
  await page.getByRole('link', { name: 'Посмотреть баллы' }).click()
  await packaging.getByRole('button', { name: 'Оформить возврат' }).click()
  await expect(packaging).toContainText('Возвращён')
  await openCabinetSection(page, 'Обзор')
  await expect(page.getByRole('listitem').filter({ hasText: 'Оплачено баллами' })).toContainText('0,00')
  await openCabinetSection(page, 'История и платежи')
  await openCabinetTab(page, 'Списания и чеки')
  await page.getByRole('combobox', { name: 'Статус', exact: true }).selectOption('success')
  const payment = page.getByRole('article').filter({ hasText: 'Оплата подписки Почта Премиум' }).first()
  await expect(payment.getByText('Выполнено', { exact: true })).toBeVisible()
  const paymentExport = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Выгрузить CSV' }).click()
  expect((await paymentExport).suggestedFilename()).toBe('payments.csv')
  await openCabinetSection(page, 'Настройки')
  await page.getByLabel('Имя', { exact: true }).fill('Тест кабинета')
  await page.getByRole('button', { name: 'Сохранить изменения', exact: true }).click()
  await expect(page.getByText('Изменения сохранены.', { exact: true })).toBeVisible()
  const consentLabel = 'Согласен, чтобы со мной связывались по email для обратной связи о работе сервиса'
  const feedback = page.getByRole('checkbox', { name: consentLabel, exact: true })
  await expect(feedback).toBeEnabled()
  await expect(feedback).not.toBeChecked()
  await page.getByText(consentLabel, { exact: true }).click()
  await expect(feedback).toBeChecked()
  await expect(feedback).toBeEnabled()
  await page.getByText(consentLabel, { exact: true }).click()
  await expect(feedback).not.toBeChecked()
  await expect(feedback).toBeEnabled()
  await page.reload()
  await expect(page.getByLabel('Имя', { exact: true })).toHaveValue('Тест кабинета')
  await expect(feedback).toBeEnabled()
  await expect(feedback).not.toBeChecked()
  const profileExport = page.waitForEvent('download')
  await page.getByRole('link', { name: 'Скачать данные аккаунта', exact: true }).click()
  expect((await profileExport).suggestedFilename()).toBe('profile.json')
  const deleteAccount = page.getByRole('button', { name: 'Удалить аккаунт', exact: true })
  const deletion = page.getByRole('dialog', { name: 'Удалить аккаунт', exact: true })
  await deleteAccount.click()
  await expect(deletion).toBeVisible()
  expect(await deletion.evaluate(element => element.matches(':modal'))).toBe(true)
  await page.keyboard.press('Escape')
  await expect(deletion).toBeHidden()
  await expect(deleteAccount).toBeFocused()
  await deleteAccount.click()
  await deletion.getByLabel('Текущий пароль', { exact: true }).fill(password)
  const confirmDelete = deletion.getByRole('button', { name: 'Удалить аккаунт', exact: true })
  await expect(confirmDelete).toBeDisabled()
  await deletion.getByText('Подтверждаю удаление аккаунта', { exact: true }).click()
  await confirmDelete.click()
  await expect(page).toHaveURL(/\/auth\/login/)
})

test('компания: сотрудник, лимит, расход, счёт и отчёт', async ({ page, browser, isMobile }) => {
  if (process.env.CABINET_TEST_LIVE_AI === '1') test.setTimeout(90_000)
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  const employeeContext = await browser.newContext({ ignoreHTTPSErrors: true })
  const employee = await employeeContext.newPage()
  const founderEmail = `corp-admin-${randomUUID()}@example.com`
  const employeeEmail = `corp-user-${randomUUID()}@example.com`

  try {
    await signup(page, base, founderEmail)
    await signup(employee, base, employeeEmail)
    const name = `Тестовая компания ${randomUUID()}`
    const taxBody = '77' + String(parseInt(randomUUID().slice(0, 8), 16) % 10000000).padStart(7, '0')
    const checksum = [2,4,10,3,5,9,4,6,8].reduce((sum, weight, index) => sum + Number(taxBody[index]) * weight, 0) % 11 % 10
    await page.goto(new URL('/business/company', base).href)
    await page.getByLabel('Наименование').fill(name)
    await page.getByLabel('ИНН', { exact: true }).fill(taxBody + checksum)
    await page.getByLabel(/КПП/).fill('773601001')
    await page.getByRole('button', { name: 'Создать компанию', exact: true }).click()
    await expect(page.getByRole('status').filter({ hasText: 'подключена' })).toBeVisible()
    await page.getByRole('button', { name: 'Консультант' }).click()
    const dialog = page.getByRole('dialog', { name: 'Консультант' })
    await dialog.getByLabel('Ваш вопрос').fill('Как добавить сотрудника в компанию?')
    await dialog.getByRole('button', { name: 'Отправить' }).click()
    await expect(dialog.getByText(/сформируйте приглашение и передайте сотруднику номер компании и код/)).toBeVisible()
    const sources = dialog.getByRole('link')
    await expect(sources).toHaveCount(1)
    await sources.click()
    await expect(page).toHaveURL(/\/business\/employees$/)
    await expect(page.getByRole('heading', { name: 'Сотрудники', exact: true })).toBeVisible()
    await page.getByLabel('Электронная почта').fill(employeeEmail)
    await page.getByRole('button', { name: 'Пригласить сотрудника', exact: true }).click()
    const invitation = page.getByRole('status').filter({ hasText: 'Передайте сотруднику номер организации' })
    await expect(invitation).toBeVisible()
    const companyID = await invitation.locator('strong').innerText()
    const code = await invitation.locator('code').innerText()
    await employee.goto(new URL('/business/employees', base).href)
    await employee.getByRole('button', { name: 'Принять приглашение', exact: true }).click()
    const accept = employee.getByRole('dialog', { name: 'Принять приглашение' })
    await accept.getByLabel('Номер организации').fill(companyID)
    await accept.getByLabel('Код приглашения').fill(code)
    await accept.getByRole('button', { name: 'Принять приглашение', exact: true }).click()
    await expect(accept).toBeHidden()
    await expect(employee.getByText('Изменения сохранены.')).toBeVisible()

    await openCabinetSection(page, 'Выгода и кэшбэк')
    await expect(page.getByRole('heading', { name: 'Корпоративные лимиты', exact: true })).toBeVisible()
    await page.getByLabel(/Общий месячный пул/).fill('200')
    await chooseDropdownOption(page, 'Выберите сотрудника', employeeEmail)
    await page.getByLabel(/Лимит сотрудника/).fill('100')
    await page.getByRole('button', { name: 'Добавить лимит' }).click()
    const saved = page.waitForResponse(response => response.url().endsWith('/limits') && response.request().method() === 'PUT')
    await page.getByRole('button', { name: 'Сохранить лимиты' }).click()
    expect((await saved).status()).toBe(204)

    await openCabinetSection(page, 'Обзор')
    await expect(page.getByRole('heading', { name: 'Категория выгоды компании', exact: true })).toBeVisible()
    await chooseDropdownOption(page, 'Выберите услугу', /Упаковка · 15,00/)
    await page.getByRole('button', { name: 'Сохранить выбор', exact: true }).click()
    await expect(page.getByText(/Упаковка · 15,00.*за единицу/)).toBeVisible()

    await openCabinetSection(employee, 'Обзор')
    await chooseDropdownOption(employee, 'Отправление', 'Упаковка')
    await employee.getByRole('button', { name: 'Провести операцию', exact: true }).click()
    const usageStatus = employee.getByRole('status').filter({ hasText: 'Расход' })
    await expect(usageStatus).toContainText(/65,00.*Экономия.*35,00/)
    const operation = Number((await usageStatus.innerText()).match(/№(\d+)/)[1])
    if (!isMobile) {
      expect((await consult(employee, base, 'business', `Операция №${operation}`, Number(companyID))).text).toMatch(/65,00.*35,00.*дополнительная льгота/)
      expect((await consult(employee, base, 'business', 'Мои лимиты', Number(companyID))).text).toContain('35,00')
      expect((await consult(page, base, 'business', `Операция №${operation}`, Number(companyID))).kind).toBe('insufficient_data')
    }

    const otherTaxBody = taxBody.slice(0, -1) + String((Number(taxBody.at(-1)) + 1) % 10)
    const otherChecksum = [2,4,10,3,5,9,4,6,8].reduce((sum, weight, index) => sum + Number(otherTaxBody[index]) * weight, 0) % 11 % 10
    const other = await authenticatedRequest(page, base, '/api/business/companies', {
      name: 'Другая тестовая компания', inn: otherTaxBody + otherChecksum, kpp: '773601001',
    })
    if (!isMobile) expect((await consult(employee, base, 'business', 'Покажи отчёт', other.id)).kind).toBe('insufficient_data')

    await openCabinetSection(page, 'История и платежи')
    await chooseDropdownOption(page, 'Выберите компанию', name)
    await openCabinetTab(page, 'Платежи и счета')
    await page.getByRole('button', { name: 'Выставить счёт', exact: true }).click()
    await page.getByRole('button', { name: 'Имитировать оплату' }).click()
    await expect(page.getByRole('status').filter({ hasText: 'оплачен' })).toBeVisible()
    const invoiceLink = page.getByRole('region', { name: 'Счета компании' }).getByRole('link', { name: 'Счёт', exact: true })
    const invoice = await page.request.get(new URL(await invoiceLink.getAttribute('href'), base).href)
    expect(invoice.status()).toBe(200)
    expect(await invoice.text()).toContain('Демонстрационный документ. Оплата имитируется.')
    await openCabinetTab(page, 'История операций')
    await expect(page.getByRole('heading', { name: 'Отчёты и документы', exact: true })).toBeVisible()
    await expect(page.getByRole('row').filter({ hasText: /65,00/ })).toContainText(/35,00/)
    for (const [format, filename] of [['CSV', 'company-usage.csv'], ['XLSX', 'company-usage.xlsx']]) {
      const download = page.waitForEvent('download')
      await page.getByRole('link', { name: `Скачать ${format}` }).click()
      expect((await download).suggestedFilename()).toBe(filename)
    }
    const company = Number(companyID)
    if (!isMobile) {
      const report = await consult(page, base, 'business', 'Сводка отчёта', company)
      expect(report.text).toMatch(/операций 1.*65,00.*35,00/)
      if (process.env.CABINET_TEST_LIVE_AI === '1') {
        await delay(1_100)
        const expenses = await consult(page, base, 'business', 'Покажи не счёт, а сводку расходов за текущий месяц', company)
        expect(expenses.topic).toBe('report')
        expect(expenses.text).toMatch(/операций 1.*65,00/)
      }
      const earlier = await consult(page, base, 'business', 'А за прошлый месяц?', company, report.topic)
      expect(earlier.text).toContain('операций 0')
      expect((await consult(employee, base, 'business', 'Покажи счёт', company)).kind).toBe('insufficient_data')
      const staff = await (await page.request.get(new URL(`/api/business/companies/${company}/employees`, base).href)).json()
      const employeeID = staff.find(item => item.email === employeeEmail).id
      await authenticatedRequest(page, base, `/api/business/companies/${company}/employees/${employeeID}`, { role: 'company_accountant' }, 'PATCH')
      expect((await consult(employee, base, 'business', 'Покажи счёт', company)).text).toContain('оплачен')
      expect((await consult(employee, base, 'business', `Операция №${operation}`, company)).kind).toBe('insufficient_data')
    }

    const launcher = page.getByRole('button', { name: 'Консультант' })
    await launcher.click()
    await expect(dialog.getByText(name, { exact: false })).toBeVisible()
    await dialog.getByLabel('Ваш вопрос').fill('Сводка отчёта')
    await dialog.getByRole('button', { name: 'Отправить' }).click()
    await expect(dialog.getByText(/операций 1/)).toBeVisible()
    await dialog.getByRole('button', { name: 'Свернуть' }).click()
    await chooseDropdownOption(page, name, other.name)
    await launcher.click()
    await expect(dialog.getByText(other.name, { exact: false })).toBeVisible()
    await expect(dialog.getByText(/операций 1/)).toHaveCount(0)
    await test.step('Бизнес на семь мест и защита от выставления старого счёта', async () => {
      await checkVersionedCompany(page, base, other)
    })
  } finally {
    await employeeContext.close()
  }
})

test('Ultra: общий выбор семьи и предложение Почта.Встреча', async ({ page, browser, isMobile }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  const memberContext = await browser.newContext({ ignoreHTTPSErrors: true })
  try {
    const member = await memberContext.newPage()
    await signup(page, base, `ultra-${randomUUID()}@example.com`)
    await signup(member, base, `family-${randomUUID()}@example.com`)
    await openCabinetSection(page, 'Подписка')
    await page.getByRole('combobox', { name: 'Тариф', exact: true }).selectOption('ultra')
    await page.getByRole('button', { name: 'Посмотреть условия' }).click()
    await page.getByText('Принимаю цену, период списания и условия отмены.', { exact: true }).click()
    await page.getByRole('button', { name: 'Перейти к оплате' }).click()
    await page.getByRole('button', { name: 'Подключить', exact: true }).click()
    await expect(page.getByRole('heading', { name: /Действует/ })).toBeVisible()

    await openCabinetSection(page, 'Выгода и кэшбэк')
    const choices = page.getByRole('group', { name: 'Преимущества на этот период' })
    for (const service of ['Упаковка', 'Платная возвратная пересылка']) {
      await choices.getByText(service, { exact: true }).click()
      await expect(choices.getByRole('checkbox', { name: new RegExp(`^${service} скидка`) })).toBeChecked()
    }
    await page.getByRole('button', { name: 'Сохранить выбор' }).click()
    await expect(page.getByRole('button', { name: 'Оформить покупку · Упаковка' })).toBeEnabled()
    await openFamilyAccess(page)
    await page.getByRole('button', { name: 'Пригласить участника', exact: true }).click()
    const invitation = page.getByRole('dialog', { name: 'Пригласить участника' })
    const code = invitation.getByLabel('Код приглашения', { exact: true })
    await expect(code).toHaveValue(/^[A-Z0-9]{26}$/)
    const token = await code.inputValue()
    await page.keyboard.press('Escape')
    await expect(invitation).toBeHidden()

    await openFamilyAccess(member)
    await member.getByLabel('Код семейного приглашения').fill(token)
    await member.getByRole('button', { name: 'Присоединиться к семье', exact: true }).click()
    await expect(member.getByText('Семейный доступ действует', { exact: true })).toBeVisible()
    await openCabinetSection(member, 'Выгода и кэшбэк')
    await member.getByRole('button', { name: 'Оформить покупку · Упаковка' }).click()
    await expect(member.getByRole('button', { name: 'Использовано · Упаковка' })).toBeDisabled()
    const extra = member.getByRole('status').filter({ hasText: 'Дополнительная операция' })
    await expect(extra).toBeVisible()
    const operation = (await extra.innerText()).match(/№(\d+)/)[1]
    if (!isMobile) {
      expect((await consult(member, base, 'personal', 'Остаток семейных льгот')).text).toContain('Общий остаток')
      expect((await consult(member, base, 'personal', `Дополнительная операция №${operation}`)).text).toContain('Применена выбранная льгота')
      expect((await consult(page, base, 'personal', `Дополнительная операция №${operation}`)).kind).toBe('insufficient_data')
    }
    await openCabinetSection(member, 'Обзор')
    await expect(member.getByRole('heading', { name: 'Моя выгода' })).toBeVisible()
    await expect(member.getByRole('listitem').filter({ hasText: 'Семейные скидки за текущие периоды' })).toContainText('30,00')
    await expect(member.getByText(/Стоимость тарифа для расчёта/)).toHaveCount(0)
    await openCabinetSection(page, 'Выгода и кэшбэк')
    await page.reload()
    await expect(page.getByRole('button', { name: 'Использовано · Упаковка' })).toBeDisabled()
    await openFamilyAccess(page)
    const remove = page.getByRole('button', { name: /Отключить участника/ })
    await remove.click()
    await expect(remove).toHaveCount(0)
    await openFamilyAccess(member)
    await expect(member.getByRole('button', { name: 'Присоединиться к семье' })).toBeVisible()

    await openCabinetSection(page, 'Выгода и кэшбэк')
    for (const count of [1, 2, 3]) {
      await page.getByRole('button', { name: 'Отметить получение подходящей посылки' }).click()
      await expect(page.getByText(`Получено ${count} из 3.`)).toBeVisible()
    }
    const checkout = page.getByRole('button', { name: 'Оплатить доставку' })
    await expect(checkout).toBeDisabled()
    await page.getByText('Доставка по адресу доступна в демосценарии', { exact: true }).click()
    await expect(page.getByRole('checkbox', { name: 'Доставка по адресу доступна в демосценарии' })).toBeChecked()
    await checkout.click()
    await expect(page.getByText('Предложение использовано в этом периоде.')).toBeVisible()
    await openCabinetSection(page, 'Обзор')
    await expect(page.getByRole('listitem').filter({ hasText: 'Скидки по личным бонусам' })).toContainText('50,00')
  } finally {
    await memberContext.close()
  }
})

test('Прогноз Семьи и подключение с допместами и выбранной категорией', async ({ page }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  await signup(page, base, `family-checkout-${randomUUID()}@example.com`)
  await page.goto(new URL('/calculator/versioned', base).href)
  await page.getByRole('spinbutton', { name: 'Количество мест' }).fill('7')
  await page.getByRole('spinbutton', { name: 'Отправление посылки' }).fill('100')
  await page.getByRole('spinbutton', { name: 'Доставка на дом' }).fill('4')
  const result = page.getByRole('region', { name: 'Результаты расчёта' })
  await expect(result.getByText('135 ₽ из 135 ₽')).toBeVisible()
  await expect(result.getByText('+168 ₽ / мес', { exact: true })).toBeVisible()
  await result.getByRole('link', { name: 'Подключить', exact: true }).click()
  await expect(page.getByLabel('Число мест')).toHaveValue('7')
  await expect(page.getByRole('checkbox', { name: 'Отправления и упаковка' })).toBeChecked()
  await expect(page.getByRole('checkbox', { name: 'Курьер и доставка' })).not.toBeChecked()
  await expect(page.getByText(/К оплате 247,00/)).toBeVisible()
  const submit = page.getByRole('button', { name: 'Оформить подписку' })
  await expect(submit).toBeDisabled()
  await page.getByRole('checkbox', { name: /Подтверждаю цену/ }).check()
  await expect(submit).toBeDisabled()
  await page.getByRole('checkbox', { name: /Соглашаюсь на обработку персональных данных для оформления/ }).check()
  await submit.click()
  const confirmation = page.getByRole('status').filter({ hasText: 'Тариф подключён.' })
  await expect(confirmation).toBeVisible()
  await confirmation.getByRole('link', { name: 'Вернуться к подписке', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Семья · Действует' })).toBeVisible()
  await page.getByRole('button', { name: 'Консультант' }).click()
  const dialog = page.getByRole('dialog', { name: 'Консультант' })
  await dialog.getByLabel('Ваш вопрос').fill('Моя подписка сейчас действует?')
  await dialog.getByRole('button', { name: 'Отправить' }).click()
  await expect(dialog.getByText(/Тариф «Семья», статус: активен/)).toBeVisible()
  await expect(dialog.getByRole('link')).toHaveAttribute('href', '/profile/subscription')
})

async function checkVersionedCompany(page, base, company) {
  await page.goto(new URL('/business/subscription/versioned', base).href)
  await page.getByRole('combobox', { name: 'Компания', exact: true }).selectOption({ label: company.name })
  await page.getByLabel('Число мест').fill('7')
  await page.getByText('Курьер и доставка', { exact: true }).click()
  await expect(page.getByRole('checkbox', { name: /^Курьер и доставка/ })).toBeChecked()
  await expect(page.getByText(/К оплате 1\s650,00/)).toBeVisible()
  await page.getByRole('checkbox', { name: /Подтверждаю цену/ }).check()
  const submit = page.getByRole('button', { name: 'Оформить подписку' })
  await expect(submit).toBeDisabled()
  await page.getByRole('checkbox', { name: /Соглашаюсь на обработку персональных данных для оформления/ }).check()
  await submit.click()
  await expect(page.getByText('Тариф подключён.')).toBeVisible()
  await page.reload()
  await page.getByRole('combobox', { name: 'Компания', exact: true }).selectOption({ label: company.name })
  await expect(page.getByText(/Действует тариф Бизнес на 7 мест/)).toBeVisible()
  const csrf = await page.request.get(new URL('/api/auth/csrf', base).href)
  const legacyInvoice = await page.request.post(new URL(`/api/business/companies/${company.id}/invoices`, base).href, {
    headers: { 'X-CSRF-Token': (await csrf.json()).token },
  })
  expect(legacyInvoice.status()).toBe(409)
}

test('консультант отвечает о составе и годовой цене тарифов в личном кабинете', async ({ page }) => {
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  await signup(page, base, `consultation-plans-${randomUUID()}@example.com`)

  const live = process.env.CABINET_TEST_LIVE_AI === '1'
  if (live) test.setTimeout(60_000)
  const ask = async question => {
    if (live) await delay(1_100)
    return consult(page, base, 'personal', question)
  }
  expect((await ask('сколько баллов у меня')).text).toContain('0,00')
  expect((await ask('коч братан кооооч')).kind).toBe('out_of_scope')
  expect((await ask('какеи виды подписок есть')).text).toMatch(/Старт.*Премиум.*Семья/s)

  const business = await ask('что в себя включает корпоративная подписка?')
  expect(business.text).toMatch(/Бизнес.*сотрудников.*Дополнительное место.*1760,00/s)
  expect(business.sources).toEqual([expect.objectContaining({ url: '/plans/business' })])

  const details = await ask('какие есть виды подписок и что каждая из них в себя включает?')
  for (const name of ['Старт', 'Премиум', 'Семья']) {
    const line = details.text.split('\n').find(row => row.startsWith(`«${name}»`))
    expect(line).toMatch(/в месяц\..*из 4 категорий/)
  }

  const annual = await ask('во сколько мне обойдется подписка премиум на год?')
  expect(annual.text).toContain('Премиум — 1188,00 ₽ за 12 месяцев.')
  expect(annual.text).toContain('ежемесячных платежей')
  expect(annual.text).not.toContain('Семья')

  const personalExpiry = await ask('когда истекут мои баллы?')
  expect(personalExpiry.kind).toBe('insufficient_data')
  expect(personalExpiry.text).toContain('нет ближайшей даты сгорания')
  const selectedPrice = await ask('сколько заплачу за двенадцать месяцев, не за Семью, а за Старт?')
  expect(selectedPrice.text).toContain('Старт — 348,00 ₽ за 12 месяцев.')
  expect(selectedPrice.text).not.toMatch(/Семья|Премиум/)
  const monthlyPrice = await ask('сколько заплачу за Премиум не на год, а за месяц?')
  expect(monthlyPrice.text).toContain('Премиум — 99,00 ₽ в месяц.')
  const selectedBenefits = await ask('за что платят при оформлении Семьи?')
  expect(selectedBenefits.text).toContain('Включено 5 участников')
  expect(selectedBenefits.text).not.toContain('«Старт»')
  await page.goto(new URL(business.sources[0].url, base).href)
  await expect(page.getByRole('heading', { name: 'Тариф «Бизнес»', exact: true })).toBeVisible()
})

test('GigaChat различает личную дату, баланс и общие правила', async ({ page }) => {
  test.skip(process.env.CABINET_TEST_LIVE_AI !== '1', 'Требуется живой GigaChat')
  test.setTimeout(90_000)
  const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
  await signup(page, base, `consultation-boundaries-${randomUUID()}@example.com`)

  const cases = [
    ['До какого числа действуют мои баллы?', 'insufficient_data', /нет ближайшей даты сгорания/],
    ['Сколько баллов осталось у меня?', 'answer', /Доступно баллов на 0,00/],
    ['Когда пропадут баллы у меня?', 'insufficient_data', /нет ближайшей даты сгорания/],
    ['Как долго вообще действуют баллы после начисления?', 'answer', /шесть календарных месяцев/],
    ['Каким процентом оплаты можно закрыть покупку баллами?', 'answer', /30%/],
    ['Сколько баллов нужно для поступления в университет?', 'out_of_scope', /Почта Премиум/],
    ['Какой срок действия у подписки Премиум?', 'answer', /30 дней/],
    ['Посчитай, окупится ли подписка на отправлениях', 'clarification', /сколько/i],
    ['Что станет с подпиской после отключения автопродления?', 'answer', /конца/],
  ]
  for (const [question, kind, fact] of cases) {
    await delay(1_100)
    const result = await consult(page, base, 'personal', question)
    expect.soft(result.kind, question).toBe(kind)
    expect.soft(result.text, question).toMatch(fact)
  }
})
