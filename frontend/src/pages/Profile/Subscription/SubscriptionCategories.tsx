import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { fetchCategories } from '../../../api/economy'
import { loadSubscriptionCategories, scheduleSubscriptionCategories } from '../../../api/subscription'

export default function SubscriptionCategories() {
  const client = useQueryClient()
  const key = ['subscription', 'categories']
  const selection = useQuery({ queryKey: key, queryFn: ({ signal }) => loadSubscriptionCategories(signal) })
  const catalog = useQuery({ queryKey: ['tariff-categories'], queryFn: ({ signal }) => fetchCategories(signal) })
  const [draft, setDraft] = useState<string[] | null>(null)
  const save = useMutation({
    mutationFn: scheduleSubscriptionCategories,
    onSuccess: data => { client.setQueryData(key, data); setDraft(null) },
  })
  const categories = catalog.data?.items
  const data = selection.data
  const chosen = draft ?? data?.next ?? data?.current
  const valid = chosen?.filter(code => categories?.some(category => category.code === code)) ?? []
  const names = (codes: string[]) => codes.map(code => categories?.find(category => category.code === code)?.name ?? code).join(', ')

  return <article className="cabinet-data__card">
    <h3>Категории подписки</h3>
    {(selection.isPending || catalog.isPending) && <p role="status">Загружаем категории…</p>}
    {(selection.isError || catalog.isError) && <p role="alert">Не удалось загрузить категории.</p>}
    {categories?.length === 0 && <p>Доступных категорий пока нет.</p>}
    {data && categories && categories.length > 0 && <form onSubmit={event => { event.preventDefault(); save.mutate(valid) }}>
      <p>В текущем периоде действуют {names(data.current)}.</p>
      {data.next && <p role="status">На следующий период сохранены {names(data.next)}.</p>}
      <fieldset disabled={save.isPending}>
        <legend>Выберите до {data.limit} категорий на следующий оплаченный период</legend>
        {categories.map(category => <label className="block" key={category.code}>
          <input type="checkbox" checked={valid.includes(category.code)}
            disabled={valid.length >= data.limit && !valid.includes(category.code)}
            onChange={event => setDraft(event.target.checked ? [...valid, category.code] : valid.filter(code => code !== category.code))} />
          {category.name}
        </label>)}
      </fieldset>
      <button type="submit" disabled={!draft || valid.length === 0 || save.isPending}>Сохранить на следующий период</button>
      {save.isError && <p role="alert">{save.error.message}</p>}
    </form>}
  </article>
}
