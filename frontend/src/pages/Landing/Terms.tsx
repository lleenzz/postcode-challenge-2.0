import { useEffect } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { ArrowLeft, ArrowRight, ExternalLink, ShieldCheck } from 'lucide-react'
import Header from '../../components/Header/Header'
import Logo from '../../components/Logo/Logo'
import './Terms.scss'

const TOC_ITEMS = [
  { id: 'offer', label: 'Оферта' },
  { id: 'cancellation', label: 'Отказ и отмена' },
  { id: 'benefit-rules', label: 'Правила бонусов' },
  { id: 'points-rules', label: 'Кэшбэк' },
  { id: 'company-rules', label: 'Корпоративный тариф' },
  { id: 'privacy', label: 'Персональные данные' },
]

export default function Terms() {
  const { hash } = useLocation()
  const activeId = hash ? hash.slice(1) : ''

  useEffect(() => {
    if (hash) {
      document.getElementById(hash.slice(1))?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    } else {
      window.scrollTo({ top: 0, behavior: 'auto' })
    }
  }, [hash])

  return (
    <div className="terms-page">
      <Header />

      <main className="terms-main">
        <div className="terms-hero">
          <Link to="/" className="terms-back">
            <ArrowLeft size={16} aria-hidden="true" />
            <span>На главную</span>
          </Link>
          <span className="terms-hero__badge">
            <ShieldCheck size={14} aria-hidden="true" />
            <span>Документация сервиса</span>
          </span>
          <h1 className="terms-hero__title">Условия Почта Премиум</h1>
          <p className="terms-hero__subtitle">
            Правила подключения и продления подписки, порядок отмены, ограничения бонусных категорий и условия
            обработки персональных данных.
          </p>
        </div>

        <nav className="terms-toc" aria-label="Разделы условий">
          {TOC_ITEMS.map((item) => (
            <Link
              key={item.id}
              to={`#${item.id}`}
              className={`terms-toc__chip${activeId === item.id ? ' is-active' : ''}`}
            >
              {item.label}
            </Link>
          ))}
        </nav>

        <div className="terms-sections">
          <section id="offer" className="terms-card terms-card--accent" aria-labelledby="offer-title">
            <div className="terms-card__head">
              <h2 id="offer-title">Оферта и условия подписки</h2>
              <span className="terms-card__tag">Допущения расчёта</span>
            </div>
            <div className="terms-card__body">
              <p>
                Подписка открывает скидки, бонусы и сервисные привилегии выбранного тарифа. Тарифные ставки и лимиты
                приведены как расчётные допущения. Перед подтверждением оформления в личном кабинете отображаются точная
                стоимость, расчётный период, срок пробного доступа и ограничения каждой льготы.
              </p>
              <p>
                Расчётный период подписки составляет один месяц (30 дней). При активном продлении после пробного или
                оплаченного периода выполняется очередное списание по стоимости, указанной в кабинете. Реквизиты
                банковских карт в системе не сохраняются.
              </p>
            </div>
            <div className="terms-card__links">
              <Link to="/#plans-title" className="terms-card__link">
                <span>Посмотреть тарифы и лимиты</span>
                <ArrowRight size={15} aria-hidden="true" />
              </Link>
              <Link to="/calculator" className="terms-card__link">
                <span>Рассчитать выгоду в калькуляторе</span>
                <ArrowRight size={15} aria-hidden="true" />
              </Link>
            </div>
          </section>

          <section id="cancellation" className="terms-card" aria-labelledby="cancellation-title">
            <div className="terms-card__head">
              <h2 id="cancellation-title">Отказ и отмена</h2>
            </div>
            <div className="terms-card__body">
              <p>
                Чтобы отключить продление, откройте «Личный кабинет» → «Подписка» → «Отменить» и подтвердите действие.
                Автопродление прекратится сразу, при этом доступ ко всем оплаченным привилегиям сохранится до конца
                текущего периода. При оформлении предзаписи отказываться от подписки не требуется.
              </p>
              <p>Право потребителя на отказ от услуги предусмотрено статьёй 32 Закона РФ № 2300-1.</p>
            </div>
            <div className="terms-card__links">
              <a
                href="https://pravo.gov.ru/proxy/ips/?docbody=&nd=102014512"
                target="_blank"
                rel="noopener noreferrer"
                className="terms-card__link"
              >
                <span>Закон РФ № 2300-1 «О защите прав потребителей»</span>
                <ExternalLink size={14} aria-hidden="true" />
              </a>
            </div>
          </section>

          <section id="benefit-rules" className="terms-card" aria-labelledby="benefit-rules-title">
            <div className="terms-card__head">
              <h2 id="benefit-rules-title">Правила использования льгот</h2>
            </div>
            <div className="terms-card__body">
              <p>
                Льготы и выбранные категории действуют в пределах текущего расчётного периода подписки. Денежный остаток
                базового и дополнительного бюджета, а также количественные лимиты отображаются в личном кабинете.
              </p>
              <p>
                В семейном тарифе действует общий остаток выбранных категорий и льгот для всех участников группы, а
                детализация операций доступна каждому участнику по его заказам.
              </p>
            </div>
          </section>

          <section id="points-rules" className="terms-card" aria-labelledby="points-rules-title">
            <div className="terms-card__head">
              <h2 id="points-rules-title">Правила начисления и списания баллов</h2>
            </div>
            <div className="terms-card__body">
              <p>
                Баллы «Почта.Бонус+» начисляются на часть стоимости, оплаченную рублями, в пределах доступного месячного
                лимита тарифа. При оплате заказа баллами можно покрыть до 30% его стоимости.
              </p>
              <p>
                Новые баллы действуют шесть календарных месяцев с даты начисления. Даты начисления, списания,
                возврата и ближайшего сгорания баллов отображаются в истории операций.
              </p>
            </div>
          </section>

          <section id="company-rules" className="terms-card" aria-labelledby="company-rules-title">
            <div className="terms-card__head">
              <h2 id="company-rules-title">Правила корпоративного тарифа</h2>
            </div>
            <div className="terms-card__body">
              <p>
                Расход по каждой корпоративной операции учитывается в лимитах компании и персональных квотах
                сотрудников. Итоговая скидка определяется условиями тарифа, остатком денежного лимита и выбранными
                бизнес-категориями.
              </p>
              <p>
                Ежемесячная сводка в корпоративном кабинете отражает проведённые операции, расходы, экономию и позволяет
                выгрузить закрывающие документы.
              </p>
            </div>
          </section>

          <section id="privacy" className="terms-card terms-card--accent" aria-labelledby="privacy-title">
            <div className="terms-card__head">
              <h2 id="privacy-title">Политика обработки данных</h2>
              <span className="terms-card__tag">152-ФЗ</span>
            </div>
            <div className="terms-card__body">
              <p>
                При оформлении предзаписи сервис сохраняет указанный email или номер телефона, выбранный тариф, дату и
                версию согласия. Срок хранения заявки составляет 30 дней — по истечении этого срока система автоматически
                удаляет заявку, контактные данные и связанные согласия. Обязательное согласие требуется только для
                обработки заявки; согласие на обратную связь даётся отдельно и добровольно.
              </p>
              <p>
                Для аналитики спроса сервис фиксирует UTM-метки, вариант отображения и события взаимодействия с
                идентификатором визита. Cookie визита действует 30 дней, а в отчёте администратора доступны только
                агрегированные показатели без персональной идентификации.
              </p>
            </div>
            <div className="terms-card__links">
              <a
                href="https://pravo.gov.ru/proxy/ips/?docbody=&nd=102108261"
                target="_blank"
                rel="noopener noreferrer"
                className="terms-card__link"
              >
                <span>Федеральный закон № 152-ФЗ «О персональных данных»</span>
                <ExternalLink size={14} aria-hidden="true" />
              </a>
            </div>
          </section>

          <section id="checkout-privacy" className="terms-card" aria-labelledby="checkout-privacy-title">
            <div className="terms-card__head">
              <h2 id="checkout-privacy-title">Обработка данных при подключении тарифа</h2>
            </div>
            <div className="terms-card__body">
              <p>
                Для оформления и обслуживания подписки сервис связывает её параметры и статус оплаты с вашей учётной
                записью. При подключении корпоративного тарифа также фиксируется идентификатор компании. Система
                сохраняет дату и версию согласия (tariff-checkout-privacy-v1).
              </p>
              <p>
                В разделе «Настройки» личного кабинета вы в любой момент можете выгрузить архив своих персональных
                данных или подать запрос на полное удаление аккаунта.
              </p>
            </div>
          </section>
        </div>
      </main>

      <footer className="terms-footer">
        <div className="terms-footer__wrap">
          <div className="terms-footer__top">
            <div className="terms-footer__brand">
              <Link to="/" className="terms-footer__logo" aria-label="Почта Премиум — на главную">
                <Logo />
              </Link>
              <p className="terms-footer__subtitle">
                Подписка Почты России на выгодную отправку, получение и корпоративную логистику.
              </p>
            </div>

            <nav className="terms-footer__nav" aria-label="Навигация в подвале">
              <div className="terms-footer__col">
                <span className="terms-footer__col-title">Сервис</span>
                <Link to="/#plans-title">Тарифы</Link>
                <Link to="/calculator">Калькулятор выгоды</Link>
                <Link to="/business">Для бизнеса</Link>
                <Link to="/auth/login">Личный кабинет</Link>
              </div>
              <div className="terms-footer__col">
                <span className="terms-footer__col-title">Документы</span>
                <Link to="/terms">Условия подписки</Link>
                <Link to="/terms#cancellation">Порядок отказа и отмены</Link>
                <Link to="/terms#privacy">Обработка персональных данных</Link>
              </div>
            </nav>
          </div>

          <div className="terms-footer__bottom">
            <p>
              Сервис «Почта Премиум». Тарифы, лимиты и партнёрские условия являются расчётными допущениями; реальные
              банковские карты не запрашиваются и не сохраняются.
            </p>
          </div>
        </div>
      </footer>
    </div>
  )
}
