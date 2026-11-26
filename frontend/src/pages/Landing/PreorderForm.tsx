import { useState, type FormEvent } from 'react'
import { useMutation } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { CheckCircle2 } from 'lucide-react'
import { AuthError } from '../../api/auth'
import { savePreorder, type PublicPlan } from '../../api/demand'
import Dropdown from '../../components/Dropdown/Dropdown'

export default function PreorderForm({ plans, plan, onPlan, version }: {
  plans: PublicPlan[]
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
      <div>
        <h2 id="preorder-title">Оставить предзапись</h2>
        <p>Укажите интересующий тариф и контакт для связи. Предзапись фиксирует условия и не запускает списание.</p>
      </div>
      {submit.isSuccess ? (
        <div className="landing__preorder-success" role="status">
          <CheckCircle2 size={32} style={{ color: 'var(--status-green)', marginBottom: 8 }} />
          <h3>Заявка успешно принята</h3>
          <p>Мы уведомим вас о запуске выбранного тарифа. Для активации преимуществ вы сможете войти в личный кабинет.</p>
        </div>
      ) : (
        <form onSubmit={send}>
          <div className="landing__field">
            <span>Тариф</span>
            <Dropdown
              options={plans.map(item => ({ value: item.code, label: item.name }))}
              value={plan}
              onChange={onPlan}
              placeholder="Выберите тариф"
              disabled={!plans.length}
            />
          </div>
          <div className="landing__field">
            <span>Способ связи</span>
            <Dropdown
              options={[{ value: 'email', label: 'Электронная почта' }, { value: 'phone', label: 'Телефон' }]}
              value={method}
              onChange={setMethod}
              placeholder="Выберите способ связи"
            />
          </div>
          <label>{method === 'email' ? 'Email' : 'Номер телефона'}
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
          <label hidden>Сайт<input name="website" tabIndex={-1} autoComplete="off" /></label>
          <label className="landing__check">
            <input type="checkbox" name="personal" required />
            <span>Согласен на обработку персональных данных для предзаписи.</span>
          </label>
          <label className="landing__check">
            <input type="checkbox" name="feedback" />
            <span>Согласен, чтобы со мной связались для обратной связи.</span>
          </label>
          <Link to="/terms#privacy">Условия обработки данных и согласия (152-ФЗ)</Link>
          <button
            type="submit"
            className="landing__button landing__button--primary"
            disabled={!version || !plans.length || !plan || submit.isPending}
          >
            {submit.isPending ? 'Отправляем…' : 'Отправить заявку'}
          </button>
          {submit.isError && (
            <p className="landing__error" role="alert">
              {submit.error instanceof AuthError && submit.error.status === 400
                ? 'Проверьте контакт, тариф и согласие.'
                : submit.error instanceof AuthError && submit.error.status === 429
                ? 'Слишком много попыток. Попробуйте через 10 минут.'
                : 'Не удалось отправить заявку. Попробуйте ещё раз.'}
            </p>
          )}
        </form>
      )}
    </section>
  )
}
