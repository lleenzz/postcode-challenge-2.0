const { test, expect } = require('@playwright/test')
const { setTimeout: delay } = require('node:timers/promises')

// The third wording in each row forms the 20-case acceptance set.
const cases = [
  ['/#plans-title', /Старт — 29,00 ₽/, 'Сколько стоит тариф Старт?', 'Цена подписки Старт?', 'Во сколько обойдётся тариф Старт?'],
  ['/#plans-title', /Премиум — 1188,00 ₽ за 12 месяцев/, 'Сколько стоит Премиум на год?', 'Цена подписки Премиум за год?', 'Сколько стоит тариф Премиум за 12 месяцев?'],
  ['/#plans-title', /Старт.*Премиум.*Семья/s, 'Какие тарифы есть?', 'Какие подписки доступны?', 'Какие тарифы предлагаете?'],
  ['/terms#offer', /30 дней/, 'На какой срок подписка?', 'Сколько действует подписка?', 'Как долго действует подписка?'],
  ['/terms#cancellation', /нажмите «Отменить» и подтвердите действие/i, 'Как отменить подписку?', 'Как отключить подписку?', 'Как отказаться от подписки?'],
  ['/profile/subscription', /поставить на паузу/i, 'Как поставить подписку на паузу?', 'Можно приостановить подписку?', 'Пауза подписки доступна?'],
  ['/profile/subscription', /возобновить/i, 'Как возобновить подписку?', 'Как отменить паузу подписки?', 'Хочу возобновить подписку после паузы'],
  ['/terms#points-rules', /шесть календарных месяцев/i, 'Как долго действуют баллы?', 'Когда сгорят баллы?', 'Какой срок действия баллов?'],
  ['/terms#points-rules', /30%/, 'Какую часть заказа можно покрыть баллами?', 'Сколько можно оплатить баллами?', 'Какой процент заказа можно покрыть баллами?'],
  ['/terms#points-rules', /начисляются на сумму/i, 'Как начисляются баллы?', 'За что начисляют баллы?', 'Как начисляют кэшбэк?'],
  ['/auth/login', /Войдите в кабинет/, 'Сколько у меня баллов?', 'Когда сгорят мои баллы?', 'Какой мой остаток баллов?', 'insufficient_data'],
  ['/auth/login', /входа/i, 'Как войти в кабинет?', 'Хочу зайти в профиль', 'Как зайти в личный кабинет?'],
  ['/auth/forgot-password', /восстановления пароля/i, 'Как восстановить пароль?', 'Забыл пароль', 'Забыла пароль от кабинета'],
  ['/auth/register', /регистрации/i, 'Как зарегистрироваться?', 'Как пройти регистрацию?', 'Как зарегистрироваться в приложении?'],
  ['/#preorder', /фиксирует интерес.*не подключает подписку и не приводит к списаниям/s, 'Что такое предзапись?', 'Зачем нужна предзапись?', 'Предзапись приведёт к списанию?'],
  ['/profile/subscription?tab=family', /Владелец создаёт приглашение.*участник вводит полученный код/s, 'Как пригласить родственника?', 'Как добавить участника семьи?', 'Как пригласить в семейную группу?'],
  ['/business/employees', /сформируйте приглашение и передайте сотруднику номер компании и код/, 'Как добавить сотрудника?', 'Как пригласить сотрудников?', 'Как добавить сотрудника в компанию?'],
  ['/terms#offer', /имитируются/i, 'Что такое демооплата?', 'Как работает демооплата?', 'Демооплата спишет деньги?'],
  [null, /помогаю с приложением/i, 'Где моя посылка?', 'Как отследить отправление?', 'Сколько стоит телефон?', 'out_of_scope'],
  ['/terms#benefit-rules', /Льготы действуют в пределах периода подписки/, 'Какие правила льгот?', 'Какие условия льгот?', 'Как действуют льготы?'],
]

for (const [set, variants] of [['development', [0, 1]], ['acceptance', [2]]]) {
  test('качество ответов ' + set, async ({ page, request }) => {
    test.setTimeout(600000)
    const base = process.env.CABINET_TEST_URL ?? 'https://localhost:8443'
    const csrf = await request.get(new URL('/api/auth/csrf', base).href)
    const headers = { 'X-CSRF-Token': (await csrf.json()).token }
    const visited = new Set()
    for (const [source, fact, first, second, third, kind = 'answer'] of cases) {
      for (const index of variants) {
        const question = [first, second, third][index]
        await delay(2100)
        const ask = () => request.post(new URL('/api/consultation', base).href, {
          headers, data: { context: 'public', question },
        })
        let response = await ask()
        if (response.status() === 429) {
          await delay(60000)
          response = await ask()
        }
        expect(response.status(), question).toBe(200)
        const answer = await response.json()
        expect.soft(answer.kind, question).toBe(kind)
        expect.soft(answer.text, question).toMatch(fact)
        expect.soft(answer.sources.map(item => item.url), question).toEqual(source ? [source] : [])
        for (const item of answer.sources) {
          if (visited.has(item.url)) continue
          const url = new URL(item.url, base)
          expect(url.origin).toBe(new URL(base).origin)
          await page.goto(url.href)
          if (url.hash) {
            await expect(page.locator(url.hash)).toBeInViewport()
            if (url.hash === '#points-rules') {
              await expect(page.locator(url.hash)).toContainText('шесть календарных месяцев')
            }
          } else {
            const heading = {
              '/auth/login': 'Вход в аккаунт',
              '/auth/register': 'Создание аккаунта',
              '/auth/forgot-password': 'Восстановление пароля',
            }[url.pathname] ?? 'Вход в аккаунт'
            await expect(page.getByRole('heading', { name: heading, exact: true })).toBeVisible()
          }
          visited.add(item.url)
        }
      }
    }
  })
}
