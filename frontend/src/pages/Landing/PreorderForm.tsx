import { useState, type FormEvent } from 'react'
import { useMutation } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { CheckCircle2, ShieldCheck, Sparkles } from 'lucide-react'
import { AuthError } from '../../api/auth'
import { savePreorder, type PublicPlan } from '../../api/demand'
import type { Tariff } from '../../api/economy'
import Dropdown from '../../components/Dropdown/Dropdown'
import { getPreorderPlanLabel } from '../../data/tariffs'

export default function PreorderForm({
  plans,
  tariffs,
  plan,
  onPlan,
  version,
}: {
  plans: PublicPlan[]
  tariffs?: Tariff[]
  plan: string
  onPlan: (value: string) => void
  version?: string
}) {
  const [method, setMethod] = useState('email')
  const submit = useMutation({ mutationFn: savePreorder, gcTime: 0 })

  function send(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!version || submit.isPending) return
    const data = new FormData(event.currentTarget)
    submit.mutate({
      email: method === 'email' ? String(data.get('contact')).trim() : '',
      phone: method === 'phone' ? String(data.get('contact')).trim() : '',
      plan_code: plan,
      personal_data_consent: data.has('personal'),
      feedback_consent: data.has('feedback'),
      consent_version: version,
      website: String(data.get('website') ?? ''),
    })
  }

  return (
    <section id="preorder" className="landing__preorder" aria-labelledby="preorder-title">
      <div className="landing__preorder-info">
        <span className="landing__preorder-badge">
          <Sparkles size={14} />
          <span>ПРОБНЫЙ ПЕРИОД 14 ДНЕЙ</span>
        </span>
        <h2 id="preorder-title">Оставить предзапись</h2>
        <p className="landing__preorder-desc">
          Зафиксируйте условия выбранного тарифа на 14 дней пробного периода. Заявка не требует привязки карты и не запускает списание.
        </p>

        <ul className="landing__preorder-perks">
          <li>
            <CheckCircle2 size={18} className="landing__preorder-perk-icon" />
            <span>Бесплатный доступ ко всем привилегиям тарифа на 14 дней</span>
          </li>
          <li>
            <CheckCircle2 size={18} className="landing__preorder-perk-icon" />
            <span>Никаких скрытых списаний — подключение подтверждается в кабинете</span>
          </li>
          <li>
            <ShieldCheck size={18} className="landing__preorder-perk-icon" />
            <span>Отмена или заморозка подписки в любой момент в 1 клик</span>
          </li>
        </ul>
      </div>

      <div className="landing__preorder-form-col">
        {submit.isSuccess ? (
          <div className="landing__preorder-success" role="status">
            <CheckCircle2 size={36} className="landing__preorder-success-icon" />
            <h3>Заявка принята</h3>
            <p>
              Мы закрепили за вами условия пробного периода 14 дней для выбранного тарифа. Для активации преимуществ перейдите в личный кабинет.
            </p>
            <Link to="/auth/login?return=subscription" className="landing__button landing__button--primary">
              Перейти в личный кабинет
            </Link>
          </div>
        ) : (
          <form onSubmit={send}>
            <div className="landing__field">
              <span>Тариф</span>
              <Dropdown
                options={plans.map((item) => ({
                  value: item.code,
                  label: getPreorderPlanLabel(item.code, tariffs),
                }))}
                value={plan}
                onChange={onPlan}
                placeholder="Выберите тариф"
                disabled={!plans.length}
              />
            </div>

            <div className="landing__field">
              <span>Способ связи</span>
              <Dropdown
                options={[
                  { value: 'email', label: 'Электронная почта' },
                  { value: 'phone', label: 'Телефон' },
                ]}
                value={method}
                onChange={setMethod}
                placeholder="Выберите способ связи"
              />
            </div>

            <label>
              {method === 'email' ? 'Email' : 'Номер телефона'}
              <input
                key={method}
                type={method === 'email' ? 'email' : 'tel'}
                name="contact"
                autoComplete={method === 'email' ? 'email' : 'tel'}
                required
                maxLength={method === 'email' ? 254 : 24}
                pattern={method === 'phone' ? String.raw`\+?[0-9 \(\)\-]{10,24}` : undefined}
                placeholder={method === 'email' ? 'name@example.ru' : '+7 900 123-45-67'}
              />
            </label>

            <label hidden>
              Сайт
              <input name="website" tabIndex={-1} autoComplete="off" />
            </label>

            <div className="landing__checks">
              <label className="landing__check">
                <input type="checkbox" name="personal" required />
                <span>Согласен на обработку персональных данных для предзаписи.</span>
              </label>
              <label className="landing__check">
                <input type="checkbox" name="feedback" />
                <span>Согласен, чтобы со мной связались для обратной связи.</span>
              </label>
            </div>

            <Link to="/terms#privacy" className="landing__preorder-legal-link">
              Условия обработки данных и согласия (152-ФЗ)
            </Link>

            <button
              type="submit"
              className="landing__button landing__button--primary landing__preorder-submit"
              disabled={!version || !plans.length || !plan || submit.isPending}
            >
              {submit.isPending ? 'Отправляем…' : 'Оформить предзапись на 14 дней'}
            </button>

            {submit.isError && (
              <p className="landing__error landing__error--inline" role="alert">
                {submit.error instanceof AuthError && submit.error.status === 400
                  ? 'Проверьте контакт, тариф и согласие.'
                  : submit.error instanceof AuthError && submit.error.status === 429
                    ? 'Слишком много попыток. Попробуйте через 10 минут.'
                    : 'Не удалось отправить заявку. Попробуйте ещё раз.'}
              </p>
            )}
          </form>
        )}
      </div>
    </section>
  )
}
