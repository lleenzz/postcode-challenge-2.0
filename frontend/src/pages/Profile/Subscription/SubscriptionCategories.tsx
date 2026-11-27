import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Check, Layers } from 'lucide-react'
import { fetchCategories } from '../../../api/economy'
import { loadSubscriptionCategories, scheduleSubscriptionCategories } from '../../../api/subscription'
import Button from '../../../components/Button/Button'

const CATEGORY_HINTS: Record<string, string> = {
  shipping_packaging: 'Скидки на нерегулируемые отправления, коробки и упаковочные материалы',
  pickup_storage: 'Продление срока хранения посылок и приоритетная выдача без очереди',
  courier_delivery: 'Льготные вызовы курьера и опция «1 курьер на всю стопку»',
  protection_returns: 'Объявленная ценность, защита отправлений и бесплатный возврат',
  press_documents_goods: 'Скидки на подписку на прессу, копии документов и товары в отделении',
  cashback: 'Повышенное начисление баллов «Почта.Бонус+» за повседневные операции',
}

export default function SubscriptionCategories() {
  const client = useQueryClient()
  const key = ['subscription', 'categories']
  const selection = useQuery({ queryKey: key, queryFn: ({ signal }) => loadSubscriptionCategories(signal) })
  const catalog = useQuery({ queryKey: ['tariff-categories'], queryFn: ({ signal }) => fetchCategories(signal) })
  const [draft, setDraft] = useState<string[] | null>(null)
  const save = useMutation({
    mutationFn: scheduleSubscriptionCategories,
    onSuccess: (data) => {
      client.setQueryData(key, data)
      setDraft(null)
    },
  })

  const categories = catalog.data?.items
  const data = selection.data
  const chosen = draft ?? data?.next ?? data?.current
  const valid = chosen?.filter((code) => categories?.some((category) => category.code === code)) ?? []
  const names = (codes: string[]) =>
    codes.map((code) => categories?.find((category) => category.code === code)?.name ?? code).join(', ')

  return (
    <article className="cabinet-data__card sub-categories">
      <div className="sub-categories__head">
        <div className="sub-categories__title-wrap">
          <span className="sub-categories__icon">
            <Layers size={18} aria-hidden="true" />
          </span>
          <div>
            <h3>Категории выгоды</h3>
            <p className="sub-categories__subtitle">
              Изменения применяются со следующего оплаченного периода
            </p>
          </div>
        </div>
        {data && (
          <span className="sub-categories__counter" aria-live="polite">
            {valid.length} из {data.limit}
          </span>
        )}
      </div>

      {(selection.isPending || catalog.isPending) && (
        <p className="sub-categories__status" role="status">
          Загружаем категории…
        </p>
      )}
      {(selection.isError || catalog.isError) && (
        <p className="cabinet-data__error" role="alert">
          Не удалось загрузить категории.
        </p>
      )}
      {categories?.length === 0 && <p>Доступных категорий пока нет.</p>}

      {data && categories && categories.length > 0 && (
        <form
          className="sub-categories__form"
          onSubmit={(event) => {
            event.preventDefault()
            save.mutate(valid)
          }}
        >
          <div className="sub-categories__periods">
            <div className="sub-categories__period-pill">
              <span>В текущем периоде:</span>
              <strong>{names(data.current)}</strong>
            </div>
            {data.next && (
              <div className="sub-categories__period-pill sub-categories__period-pill--next" role="status">
                <span>На следующий период:</span>
                <strong>{names(data.next)}</strong>
              </div>
            )}
          </div>

          <fieldset className="sub-categories__fieldset" disabled={save.isPending}>
            <legend className="sub-categories__legend">
              Выберите до {data.limit} категорий на следующий оплаченный период (доступно {categories.length})
            </legend>
            <div className="sub-categories__grid">
              {categories.map((category) => {
                const isSelected = valid.includes(category.code)
                const isDisabled = valid.length >= data.limit && !isSelected

                return (
                  <label
                    key={category.code}
                    className={`sub-categories__card${isSelected ? ' is-selected' : ''}${isDisabled ? ' is-disabled' : ''}`}
                  >
                    <input
                      type="checkbox"
                      className="sub-categories__checkbox"
                      checked={isSelected}
                      disabled={isDisabled}
                      onChange={(event) =>
                        setDraft(
                          event.target.checked
                            ? [...valid, category.code]
                            : valid.filter((code) => code !== category.code),
                        )
                      }
                    />
                    <span className="sub-categories__check" aria-hidden="true">
                      {isSelected && <Check size={14} />}
                    </span>
                    <span className="sub-categories__card-body">
                      <strong>{category.name}</strong>
                      <small>{CATEGORY_HINTS[category.code] ?? 'Скидки и привилегии внутри выбранной категории'}</small>
                    </span>
                  </label>
                )
              })}
            </div>
          </fieldset>

          <div className="sub-categories__footer">
            <Button
              type="submit"
              variant="btn-blue"
              size="sm"
              text={save.isPending ? 'Сохраняем…' : 'Сохранить на следующий период'}
              disabled={!draft || valid.length === 0 || save.isPending}
            />
            {save.isSuccess && !draft && (
              <span className="sub-categories__saved" role="status">
                Набор категорий обновлён на следующий период.
              </span>
            )}
          </div>
          {save.isError && (
            <p className="cabinet-data__error" role="alert">
              {save.error.message}
            </p>
          )}
        </form>
      )}
    </article>
  )
}
