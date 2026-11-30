import type { PublicPlan } from '../api/demand'
import type { Mode, Tariff } from '../api/economy'
import type { PlanBonus } from '../api/subscription'

export type TariffSlug = 'start' | 'premium' | 'family' | 'business'
export type PreorderPlanCode = 'standard' | 'pro' | 'ultra' | 'business'

export interface TariffCatalogMeta {
  slug: TariffSlug
  preorderCode: PreorderPlanCode
  name: string
  audience: Mode
  audienceLabel: string
  defaultPriceKopecks: number
  baseBudgetKopecks: number
  extraBudgetKopecks: number
  includedSeats: number
  extraSeatPriceKopecks: number | null
  categoryLimit: number
  totalCategories: number
  badge?: string
  isRecommended?: boolean
  isBusiness?: boolean
  tagline: string
  overview: string
  seatsSummary: string
  landingFeatures: [string, string, string]
  fastTrackSummary: string
  courierSummary: string
  pauseSummary: string
  detailedLimits: Array<{ title: string; value: string; note?: string }>
  worthItFor: string[]
  notWorthItFor: string[]
}

export const TARIFF_ORDER: TariffSlug[] = ['start', 'premium', 'family', 'business']

export const SLUG_TO_PREORDER_CODE: Record<TariffSlug, PreorderPlanCode> = {
  start: 'standard',
  premium: 'pro',
  family: 'ultra',
  business: 'business',
}

export const PREORDER_CODE_TO_SLUG: Record<PreorderPlanCode, TariffSlug> = {
  standard: 'start',
  pro: 'premium',
  ultra: 'family',
  business: 'business',
}

export const TARIFF_CATALOG: Record<TariffSlug, TariffCatalogMeta> = {
  start: {
    slug: 'start',
    preorderCode: 'standard',
    name: 'Старт',
    audience: 'b2c',
    audienceLabel: 'Для частных лиц',
    defaultPriceKopecks: 2900,
    baseBudgetKopecks: 1500,
    extraBudgetKopecks: 4500,
    includedSeats: 1,
    extraSeatPriceKopecks: null,
    categoryLimit: 1,
    totalCategories: 4,
    tagline: 'Базовая выгода для 1–2 посылок в месяц и визитов без очереди',
    overview:
      'Входной тариф для тех, кто пользуется Почтой России несколько раз в месяц. Вы выбираете 1 ключевую категорию скидок и получаете приоритетные визиты в отделение по цене чашки кофе.',
    seatsSummary: '1 участник',
    landingFeatures: [
      '1 категория скидок на выбор из 4',
      '2 приоритетных визита без очереди в месяц',
      'Бюджет выгоды: 15 ₽ базовый + 45 ₽ доп.',
    ],
    fastTrackSummary: 'До 2 визитов в месяц без очереди',
    courierSummary: 'Базовые условия курьерской доставки',
    pauseSummary: 'Автопауза и заморозка через личный кабинет',
    detailedLimits: [
      { title: 'Конструктор категорий', value: '1 из 4 категорий', note: 'Можно сменить со следующего периода' },
      { title: 'Базовый бюджет скидок', value: '15 ₽ / мес.', note: 'Нерегулируемые отправления, упаковка, хранение' },
      { title: 'Дополнительный бюджет', value: 'до 45 ₽ / мес.', note: 'Срабатывает при наличии маржи услуги' },
      { title: 'Приоритет в отделении', value: '2 визита / мес.', note: 'Экономия времени в «Зелёные часы» и пиковые периоды' },
      { title: 'Хранение', value: '−50% на платные дни', note: 'В выбранной категории «Получение и хранение»' },
      { title: 'Уведомления и копии', value: 'SMS/Push + до 5 копий', note: 'Уведомления о статусах и документы для Госуслуг' },
    ],
    worthItFor: [
      'Вы отправляете или получаете 1–3 посылки в месяц',
      'Нужна одна конкретная льгота — например, скидка на упаковку или продление хранения',
      'Хотите проходить в отделение быстрее без переплаты за лишние опции',
    ],
    notWorthItFor: [
      'Вы регулярно вызываете курьера на дом — в тарифе «Премиум» курьер выгоднее',
      'Планируете пользоваться подпиской всей семьёй — лучше подойдёт «Семья»',
      'Отправляете более 5–6 посылок ежемесячно — лимит бюджета быстро исчерпается',
    ],
  },
  premium: {
    slug: 'premium',
    preorderCode: 'pro',
    name: 'Премиум',
    audience: 'b2c',
    audienceLabel: 'Для частных лиц',
    defaultPriceKopecks: 9900,
    baseBudgetKopecks: 5500,
    extraBudgetKopecks: 14500,
    includedSeats: 1,
    extraSeatPriceKopecks: null,
    categoryLimit: 2,
    totalCategories: 4,
    badge: 'ВЫБОР ПОЛЬЗОВАТЕЛЕЙ',
    isRecommended: true,
    tagline: 'Оптимальный баланс скидок, пакетного курьера и приоритета',
    overview:
      'Самый популярный тариф для активных отправителей и покупателей маркетплейсов. Включает 2 категории скидок, расширенный бюджет выгоды и уникальную опцию «1 курьер на всю стопку» до 5 посылок за один приезд.',
    seatsSummary: '1 участник',
    landingFeatures: [
      '2 категории скидок из 4 + «1 курьер на стопку»',
      '6 приоритетных визитов без очереди в месяц',
      'Бюджет выгоды: 55 ₽ базовый + 145 ₽ доп.',
    ],
    fastTrackSummary: 'До 6 визитов в месяц без очереди',
    courierSummary: '1 курьер на стопку до 5 посылок',
    pauseSummary: 'Умная автопауза при простое и заморозка в 1 клик',
    detailedLimits: [
      { title: 'Конструктор категорий', value: '2 из 4 категорий', note: 'Гибкая комбинация под ваши задачи' },
      { title: 'Базовый бюджет скидок', value: '55 ₽ / мес.', note: 'Гарантированный пул на основные операции' },
      { title: 'Дополнительный бюджет', value: 'до 145 ₽ / мес.', note: 'Фиксированные скидки по специальным предложениям' },
      { title: 'Приоритет в отделении', value: '6 визитов / мес.', note: 'Быстрая выдача и приём без общей очереди' },
      { title: 'Пакетный курьер', value: 'до 5 посылок за 1 вызов', note: 'Опция «1 курьер на всю стопку»' },
      { title: 'Хранение и возврат', value: '−50% на платные дни и платный возврат', note: 'В выбранных категориях' },
    ],
    worthItFor: [
      'Вы отправляете от 3 до 10 посылок в месяц или продаёте вещи на досках объявлений',
      'Регулярно вызываете курьера и хотите объединять несколько посылок в одну заявку',
      'Важно иметь запас по срокам хранения и возможность переадресации',
    ],
    notWorthItFor: [
      'Вы бываете на почте реже раза в месяц — тариф «Старт» окупится быстрее',
      'Посылками пользуются несколько членов семьи — выгоднее объединиться в «Семье»',
      'У вас коммерческие партии с закрывающими документами — нужен «Бизнес»',
    ],
  },
  family: {
    slug: 'family',
    preorderCode: 'ultra',
    name: 'Семья',
    audience: 'family',
    audienceLabel: 'Для семьи и близких',
    defaultPriceKopecks: 16900,
    baseBudgetKopecks: 9500,
    extraBudgetKopecks: 25500,
    includedSeats: 5,
    extraSeatPriceKopecks: 3900,
    categoryLimit: 3,
    totalCategories: 4,
    tagline: 'Единая подписка до 5 человек с общим бюджетом и 3 категориями',
    overview:
      'Семейный доступ для домохозяйства до 5 человек с возможностью докупить дополнительные места по 39 ₽/мес. Общий бюджет выгоды, 3 выбранные категории из 4 и 10 приоритетных визитов в отделение.',
    seatsSummary: 'До 5 человек (доп. место 39 ₽/мес.)',
    landingFeatures: [
      'До 5 участников в подписке + общий бюджет',
      '3 категории скидок из 4 и 10 визитов Fast-Track',
      'Бюджет выгоды: 95 ₽ базовый + 255 ₽ доп.',
    ],
    fastTrackSummary: 'До 10 визитов в месяц на семью',
    courierSummary: 'До 3 льготных вызовов курьера в месяц',
    pauseSummary: 'Общее управление подпиской и паузой у владельца',
    detailedLimits: [
      { title: 'Участники подписки', value: 'До 5 человек включено', note: 'Дополнительное место — 39 ₽ / мес.' },
      { title: 'Конструктор категорий', value: '3 из 4 категорий', note: 'Общие выбранные категории для всей семьи' },
      { title: 'Базовый бюджет скидок', value: '95 ₽ / мес.', note: 'Распределяется между участниками семьи' },
      { title: 'Дополнительный бюджет', value: 'до 255 ₽ / мес.', note: 'Максимальный пул на доп. сервисы' },
      { title: 'Приоритет в отделении', value: '10 визитов / мес.', note: 'По записи для любого участника семьи' },
      { title: 'Хранение', value: '−50% на платные дни', note: 'В выбранной категории «Получение и хранение»' },
    ],
    worthItFor: [
      'В семье 2–5 человек регулярно получают заказы, письма или отправляют посылки',
      'Вы помогаете родителям или близким с получением и хранением отправлений',
      'Нужно сразу 3 категории скидок вместо 1–2 и скидка на платное хранение',
    ],
    notWorthItFor: [
      'Вы пользуетесь услугами Почты России в одиночку — переплата за 5 мест не окупится',
      'Нужны закрывающие документы, УПД/акты и оплата по счёту юрлица — выберите «Бизнес»',
    ],
  },
  business: {
    slug: 'business',
    preorderCode: 'business',
    name: 'Бизнес',
    audience: 'b2b',
    audienceLabel: 'Для компаний и ИП',
    defaultPriceKopecks: 125000,
    baseBudgetKopecks: 74000,
    extraBudgetKopecks: 176000,
    includedSeats: 5,
    extraSeatPriceKopecks: 20000,
    categoryLimit: 3,
    totalCategories: 4,
    badge: 'B2B РЕШЕНИЕ',
    isBusiness: true,
    tagline: 'До 5 сотрудников + бесплатный бухгалтер, единый счёт и акты',
    overview:
      'Корпоративный тариф для интернет-магазинов, селлеров и офисов. В пакет входят 5 рабочих мест сотрудников (бухгалтер добавляется бесплатно без расхода мест), партионный приём без очередей, лимиты по ролям и закрывающие документы.',
    seatsSummary: 'До 5 сотрудников + бесплатный бухгалтер (доп. место 200 ₽/мес.)',
    landingFeatures: [
      '5 рабочих мест + бесплатный доступ для бухгалтера',
      'Доп. место — 200 ₽ / мес. (+115 ₽ и +185 ₽ к лимитам)',
      'Выгода до 2 500 ₽ / мес.: 740 ₽ в 3 из 4 категорий + 1 760 ₽ акции',
    ],
    fastTrackSummary: 'Безлимитный партионный Fast-Track в отделении',
    courierSummary: 'Скидка на курьера и сбор партий (15%)',
    pauseSummary: 'Разовый 30-дневный период, контроль перерасхода',
    detailedLimits: [
      { title: 'Сотрудники и роли', value: '5 мест + бесплатный бухгалтер', note: 'Доп. место — 200 ₽ / мес. (+115 ₽ и +185 ₽ к лимитам)' },
      { title: 'Конструктор категорий', value: '3 из 4 категорий', note: 'Отправления, хранение, курьер и защита' },
      { title: 'Базовый бюджет компании', value: '740 ₽ / мес.', note: 'Обычные скидки в выбранных категориях' },
      { title: 'Дополнительный бюджет', value: 'до 1 760 ₽ / мес.', note: 'Специальные предложения (всего выгода до 2 500 ₽ / мес.)' },
      { title: 'Партионный приём', value: 'Безлимитный Fast-Track', note: 'Приём партий без общей очереди отделения' },
      { title: 'Финансы и отчётность', value: 'Счета, акты, CSV/XLSX', note: 'Контроль лимитов по каждому сотруднику' },
    ],
    worthItFor: [
      'У вас интернет-магазин, офис или точка выдачи с регулярными отправками',
      'Важно распределять лимиты между сотрудниками и давать доступ бухгалтеру',
      'Нужны закрывающие документы, единый счёт и безлимитный партионный Fast-Track',
    ],
    notWorthItFor: [
      'Вы отправляете посылки как физлицо без юрлица или ИП — выберите «Премиум» или «Семью»',
      'В компании менее 5–10 отправлений в месяц — корпоративный тариф избыточен',
    ],
  },
}

export interface MergedTariff extends TariffCatalogMeta {
  priceKopecks: number
  isAssumption: boolean
  trialDays: number
  apiBonuses: PlanBonus[]
  apiTariff?: Tariff
  apiPlan?: PublicPlan
}

export function resolveTariffSlug(raw?: string): TariffSlug | null {
  if (!raw) return null
  if (raw in TARIFF_CATALOG) return raw as TariffSlug
  if (raw in PREORDER_CODE_TO_SLUG) return PREORDER_CODE_TO_SLUG[raw as PreorderPlanCode]
  return null
}

export function formatRubles(kopecks: number): string {
  return (kopecks / 100).toLocaleString('ru-RU', {
    style: 'currency',
    currency: 'RUB',
    maximumFractionDigits: 2,
    minimumFractionDigits: 0,
  })
}

export function formatBonusLimits(bonus: PlanBonus): string {
  const details = bonus.details
  if (details.pending_terms?.length) return 'Условия уточняются'
  return (
    [
      details.percent !== null && `${details.percent}%`,
      details.monthly_limit !== null && `до ${details.monthly_limit} раз/мес.`,
      details.monthly_cap_minor !== null && `до ${formatRubles(details.monthly_cap_minor)}/мес.`,
      details.extra_days !== null && `+${details.extra_days} дн.`,
      details.free_calls !== undefined && `${details.free_calls} бесплатно/мес.`,
      details.discount_after_free_calls !== undefined && `скидка ${details.discount_after_free_calls}%`,
    ]
      .filter(Boolean)
      .join(' · ') || 'Условия в описании'
  )
}

export function mergeTariffCatalog(apiTariffs?: Tariff[], apiPlans?: PublicPlan[]): MergedTariff[] {
  return TARIFF_ORDER.map((slug) => {
    const meta = TARIFF_CATALOG[slug]
    const apiTariff = apiTariffs?.find((t) => t.code === slug)
    const apiPlan = apiPlans?.find((p) => p.code === meta.preorderCode)

    return {
      ...meta,
      name: apiTariff?.name ?? meta.name,
      priceKopecks: apiTariff?.price_kopecks ?? meta.defaultPriceKopecks,
      includedSeats: apiTariff?.included_seats ?? meta.includedSeats,
      extraSeatPriceKopecks: apiTariff ? apiTariff.extra_seat_price_kopecks : meta.extraSeatPriceKopecks,
      categoryLimit: apiTariff?.category_limit ?? meta.categoryLimit,
      isAssumption: apiTariff?.is_assumption ?? apiPlan?.is_assumption ?? true,
      trialDays: apiPlan?.trial_days ?? 14,
      apiBonuses: apiPlan?.bonuses ?? [],
      apiTariff,
      apiPlan,
    }
  })
}

export function getPreorderPlanLabel(code: string, apiTariffs?: Tariff[]): string {
  const slug = resolveTariffSlug(code)
  if (!slug) return code
  const meta = TARIFF_CATALOG[slug]
  const live = apiTariffs?.find((t) => t.code === slug)
  return live?.name ?? meta.name
}

export interface CategoryDetails {
  badge?: string
  businessBadge?: string
  description: string
  businessDescription?: string
}

export const CATEGORY_DETAILS: Record<string, CategoryDetails> = {
  shipping_packaging: {
    badge: 'Скидка 5–30%',
    businessBadge: 'Скидка 5–15%',
    businessDescription: 'Скидка 5% на отправления и 15% на упаковку.',
    description: 'Скидка 5% на отправления и 30% на упаковку.',
  },
  pickup_storage: {
    badge: 'Скидка 50%',
    description: 'Скидка 50% на платные дни хранения посылок.',
  },
  courier_delivery: {
    badge: 'Скидка 20%',
    businessBadge: 'Скидка 15%',
    description: 'Скидка 20% на платную доставку на дом.',
    businessDescription: 'Скидка 15% на вызов курьера.',
  },
  protection_returns: {
    badge: 'Скидка 30–50%',
    businessBadge: 'Скидка 20–30%',
    businessDescription: 'Скидка 30% на защиту и 20% на платный возврат.',
    description: 'Скидка 30% на защиту и 50% на платный возврат.',
  },
  press_documents_goods: {
    badge: 'Скидка 10%',
    description: 'Скидка 10% на подписку на прессу, копирование документов и товары в отделении.',
  },
  cashback: {
    badge: 'Кэшбэк до 5%',
    description: 'Повышенное начисление баллов «Почта.Бонус+» за повседневные почтовые операции.',
  },
}

export function getCategoryDetails(code: string, isBusiness = false): { badge?: string; description: string } {
  const details = CATEGORY_DETAILS[code]
  if (!details) {
    return {
      description: 'Скидки и привилегии по услугам выбранной категории в пределах бюджета тарифа.',
    }
  }
  return {
    badge: isBusiness ? (details.businessBadge ?? details.badge) : details.badge,
    description: isBusiness ? (details.businessDescription ?? details.description) : details.description,
  }
}

export function formatCategoryLimitHeading(limit: number): string {
  if (limit === 1) return 'Выберите 1 категорию'
  return `Выберите до ${limit} категорий`
}
