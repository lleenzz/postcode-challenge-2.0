import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Check, ChevronLeft, ChevronRight, Copy, KeyRound, Plus, ShieldAlert, Trash2 } from 'lucide-react'
import { Link } from 'react-router-dom'
import { getCsrf, loadSession } from '../../../api/auth'
import { readJson } from '../../../api/http'
import Button from '../../../components/Button/Button'
import Checkbox from '../../../components/Checkbox/Checkbox'
import { selectConsultationCompany } from '../../../components/Consultation/company'
import Dropdown from '../../../components/Dropdown/Dropdown'
import Modal from '../../../components/Modal/Modal'
import Pagination from '../../../components/Pagination/Pagination'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import './Settings.scss'

interface Company {
  id: number
  name: string
  role: 'company_admin' | 'company_user' | 'company_accountant'
}

interface ApiKey {
  id: number
  scopes: string[]
  created_at?: string
  revoked_at: string | null
}

const SCOPE_OPTIONS = [
  {
    value: 'reports:read',
    label: 'Чтение отчётов',
    description: 'Выгрузка и просмотр отчётов по операциям и экономии компании.',
  },
  {
    value: 'invoices:read',
    label: 'Чтение счетов',
    description: 'Получение списка корпоративных счетов и статусов оплаты.',
  },
  {
    value: 'webhooks:read',
    label: 'Подписанные события',
    description: 'Чтение подписанных снимков событий для внешних систем.',
  },
] as const

const SCOPE_LABELS: Record<string, string> = Object.fromEntries(
  SCOPE_OPTIONS.map((option) => [option.value, option.label]),
)

const base = '/api/business/companies'

async function getJson<T>(path: string, signal: AbortSignal): Promise<T> {
  const response = await fetch(path, { signal })
  if (!response.ok) throw new Error('Не удалось загрузить данные компании.')
  return readJson<T>(response)
}

async function mutateJson<T>(path: string, method: string, payload?: object): Promise<T | undefined> {
  const { token } = await getCsrf()
  const response = await fetch(path, {
    method,
    headers: {
      'X-CSRF-Token': token,
      ...(payload && { 'Content-Type': 'application/json' }),
    },
    body: payload && JSON.stringify(payload),
  })
  if (!response.ok) throw new Error('Операция не выполнена. Проверьте права доступа и повторите попытку.')
  if (response.status !== 204) return readJson<T>(response)
}

export default function Settings() {
  const client = useQueryClient()
  const { data: session } = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const [companyPages, setCompanyPages] = useState([0])
  const [companyID, setCompanyID] = useState('')
  const [keyPages, setKeyPages] = useState([0])
  const [scope, setScope] = useState<string>('reports:read')
  const [secret, setSecret] = useState('')
  const [copied, setCopied] = useState(false)
  const [keyToRevoke, setKeyToRevoke] = useState<ApiKey | null>(null)

  const companyAfter = companyPages[companyPages.length - 1]
  const keyBefore = keyPages[keyPages.length - 1]

  const companies = useQuery({
    queryKey: ['business-companies', session?.id, 'settings', companyAfter],
    enabled: Boolean(session),
    queryFn: ({ signal }) => getJson<Company[]>(`${base}?after=${companyAfter}`, signal),
  })

  const adminCompanies = (companies.data ?? []).filter((item) => item.role === 'company_admin')
  const selectedCompany = adminCompanies.find((item) => String(item.id) === companyID) ?? adminCompanies[0]

  useEffect(() => {
    if (!companyID && selectedCompany) {
      setCompanyID(String(selectedCompany.id))
    }
  }, [companyID, selectedCompany])

  const companyPath = selectedCompany ? `${base}/${selectedCompany.id}` : ''
  const keysQueryKey = ['corporate-keys', session?.id, companyPath]

  const keys = useQuery({
    queryKey: [...keysQueryKey, keyBefore],
    enabled: Boolean(session && companyPath),
    queryFn: ({ signal }) => getJson<ApiKey[]>(`${companyPath}/keys${keyBefore ? `?before=${keyBefore}` : ''}`, signal),
  })

  const createKey = useMutation({
    mutationFn: () => mutateJson<{ id: number; token: string }>(`${companyPath}/keys`, 'POST', { scope }),
    onSuccess: async (result) => {
      if (result?.token) {
        setSecret(result.token)
        setCopied(false)
        setKeyPages([0])
      }
      await client.invalidateQueries({ queryKey: keysQueryKey })
    },
  })

  const revokeKey = useMutation({
    mutationFn: (id: number) => mutateJson<never>(`${companyPath}/keys/${id}`, 'DELETE'),
    onSuccess: async () => {
      setKeyToRevoke(null)
      await client.invalidateQueries({ queryKey: keysQueryKey })
    },
  })

  function handleSelectCompany(value: string) {
    setCompanyID(value)
    setKeyPages([0])
    setSecret('')
    setCopied(false)
    createKey.reset()
    revokeKey.reset()
    if (session) {
      selectConsultationCompany(session.id, adminCompanies.find((item) => String(item.id) === value))
    }
  }

  async function handleCopySecret() {
    if (!secret || !navigator.clipboard) return
    try {
      await navigator.clipboard.writeText(secret)
      setCopied(true)
    } catch {
      setCopied(false)
    }
  }

  const nextCompany = companies.data?.[19]?.id
  const nextKeys = keys.data?.[19]?.id

  return (
    <CabinetSection title="Настройки" description="Ключи корпоративного API и интеграции">
      <div className="business-settings">
        {companies.isPending && (
          <p className="business-settings__loading" role="status">
            Загружаем компании…
          </p>
        )}

        {companies.isError && (
          <p className="cabinet-data__error" role="alert">
            {companies.error.message}
          </p>
        )}

        {companies.isSuccess && adminCompanies.length === 0 && (
          <section className="business-settings__empty">
            <span className="business-settings__icon">
              <KeyRound size={20} aria-hidden="true" />
            </span>
            <h2>Нет доступных компаний</h2>
            <p>
              Создайте компанию или получите роль администратора, чтобы выпускать и отзывать ключи корпоративного API.
            </p>
            <Link to="/business/company" className="btn btn-blue sm">
              Создать компанию
            </Link>
          </section>
        )}

        {selectedCompany && (
          <>
            {adminCompanies.length > 1 && (
              <div className="business-settings__selector">
                <span>Компания</span>
                <Dropdown
                  options={adminCompanies.map((item) => ({ value: String(item.id), label: item.name }))}
                  value={String(selectedCompany.id)}
                  onChange={handleSelectCompany}
                />
              </div>
            )}

            <section className="business-settings__card" aria-labelledby="create-api-key-title">
              <div className="business-settings__card-head">
                <span className="business-settings__icon">
                  <KeyRound size={19} aria-hidden="true" />
                </span>
                <div>
                  <h2 id="create-api-key-title">Выпуск нового API-ключа</h2>
                  <p>Выберите уровень доступа для интеграции. Полное значение ключа показывается один раз.</p>
                </div>
              </div>

              <div className="business-settings__scopes" role="radiogroup" aria-label="Уровень доступа ключа">
                {SCOPE_OPTIONS.map((option) => {
                  const isSelected = scope === option.value
                  return (
                    <div
                      key={option.value}
                      className={`business-settings__scope-card${isSelected ? ' is-selected' : ''}`}
                    >
                      <Checkbox
                        checked={isSelected}
                        disabled={createKey.isPending}
                        onChange={() => setScope(option.value)}
                        label={
                          <span className="business-settings__scope-text">
                            <strong>{option.label}</strong>
                            <code>{option.value}</code>
                            <small>{option.description}</small>
                          </span>
                        }
                      />
                    </div>
                  )
                })}
              </div>

              <div className="business-settings__create-actions">
                <Button
                  type="button"
                  text="Создать ключ"
                  icon={<Plus size={16} aria-hidden="true" />}
                  loading={createKey.isPending}
                  onClick={() => {
                    setSecret('')
                    setCopied(false)
                    createKey.mutate()
                  }}
                />
              </div>

              {createKey.isError && (
                <p className="cabinet-data__error" role="alert">
                  {createKey.error.message}
                </p>
              )}

              {secret && (
                <div className="business-settings__secret-box" role="status">
                  <div className="business-settings__secret-head">
                    <strong>Сохраните ключ — он показан только один раз</strong>
                    <Button
                      type="button"
                      text={copied ? 'Скопировано' : 'Копировать'}
                      variant="btn-outline"
                      size="sm"
                      icon={copied ? <Check size={15} aria-hidden="true" /> : <Copy size={15} aria-hidden="true" />}
                      onClick={() => void handleCopySecret()}
                    />
                  </div>
                  <code className="business-settings__secret-code">{secret}</code>
                </div>
              )}
            </section>

            <section className="business-settings__card" aria-labelledby="api-keys-list-title">
              <div className="business-settings__card-head">
                <span className="business-settings__icon business-settings__icon--sand">
                  <ShieldAlert size={19} aria-hidden="true" />
                </span>
                <div>
                  <h2 id="api-keys-list-title">Ключи корпоративного API</h2>
                  <p>Отслеживайте активные токены доступа и при необходимости отзывайте скомпрометированные ключи.</p>
                </div>
              </div>

              {keys.isPending && (
                <p className="business-settings__notice" role="status">
                  Загружаем ключи…
                </p>
              )}
              {keys.isError && (
                <p className="cabinet-data__error" role="alert">
                  {keys.error.message}
                </p>
              )}
              {revokeKey.isError && (
                <p className="cabinet-data__error" role="alert">
                  {revokeKey.error.message}
                </p>
              )}

              {keys.data?.length === 0 && (
                <p className="business-settings__notice">
                  Ключей пока нет. Выпустите первый ключ выше, чтобы подключить внешние отчёты или интеграции.
                </p>
              )}

              {!!keys.data?.length && (
                <div className="business-settings__table-wrap" tabIndex={0} role="region" aria-label="Список API-ключей">
                  <table>
                    <thead>
                      <tr>
                        <th scope="col">Ключ</th>
                        <th scope="col">Права доступа</th>
                        <th scope="col">Создан</th>
                        <th scope="col">Статус</th>
                        <th scope="col">Действия</th>
                      </tr>
                    </thead>
                    <tbody>
                      {keys.data.map((item) => (
                        <tr key={item.id}>
                          <td data-label="Ключ">
                            <strong>№{item.id}</strong>
                          </td>
                          <td data-label="Права доступа">
                            <div className="business-settings__scopes-cell">
                              {item.scopes.map((entry) => (
                                <span key={entry} className="business-settings__scope-pill">
                                  {SCOPE_LABELS[entry] ?? entry}
                                  <code>{entry}</code>
                                </span>
                              ))}
                            </div>
                          </td>
                          <td data-label="Создан">
                            {item.created_at ? new Date(item.created_at).toLocaleDateString('ru-RU') : '—'}
                          </td>
                          <td data-label="Статус">
                            <span
                              className={`business-settings__status ${item.revoked_at ? 'is-revoked' : 'is-active'}`}
                            >
                              {item.revoked_at ? 'Отозван' : 'Активен'}
                            </span>
                          </td>
                          <td data-label="Действия">
                            {item.revoked_at ? (
                              <span className="business-settings__revoked-date">
                                Отозван {new Date(item.revoked_at).toLocaleDateString('ru-RU')}
                              </span>
                            ) : (
                              <Button
                                type="button"
                                text="Отозвать ключ"
                                variant="btn-danger-outline"
                                size="sm"
                                icon={<Trash2 size={15} aria-hidden="true" />}
                                disabled={revokeKey.isPending}
                                onClick={() => {
                                  revokeKey.reset()
                                  setKeyToRevoke(item)
                                }}
                              />
                            )}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}

              <Pagination
                previous={keyPages.length > 1 ? () => setKeyPages(keyPages.slice(0, -1)) : undefined}
                next={nextKeys ? () => setKeyPages([...keyPages, nextKeys]) : undefined}
              />
            </section>
          </>
        )}

        {(companyPages.length > 1 || Boolean(nextCompany)) && (
          <div className="business-settings__pagination">
            {companyPages.length > 1 && (
              <Button
                type="button"
                text="Предыдущие компании"
                variant="btn-outline"
                size="sm"
                icon={<ChevronLeft size={16} aria-hidden="true" />}
                onClick={() => {
                  setCompanyID('')
                  setCompanyPages(companyPages.slice(0, -1))
                }}
              />
            )}
            {nextCompany && (
              <Button
                type="button"
                text="Следующие компании"
                variant="btn-outline"
                size="sm"
                icon={<ChevronRight size={16} aria-hidden="true" />}
                onClick={() => {
                  setCompanyID('')
                  setCompanyPages([...companyPages, nextCompany])
                }}
              />
            )}
          </div>
        )}

        <Modal isOpen={Boolean(keyToRevoke)} onClose={() => setKeyToRevoke(null)} title="Отозвать API-ключ">
          <div className="business-settings__modal">
            <p>
              Ключ <strong>№{keyToRevoke?.id}</strong> ({keyToRevoke?.scopes.join(', ')}) сразу перестанет работать.
              Восстановить отозванный ключ нельзя.
            </p>
            <div className="business-settings__modal-actions">
              <Button
                type="button"
                text="Отозвать ключ"
                variant="btn-danger-outline"
                loading={revokeKey.isPending}
                onClick={() => {
                  if (keyToRevoke) revokeKey.mutate(keyToRevoke.id)
                }}
              />
              <Button
                type="button"
                text="Отмена"
                variant="btn-outline"
                disabled={revokeKey.isPending}
                onClick={() => setKeyToRevoke(null)}
              />
            </div>
          </div>
        </Modal>
      </div>
    </CabinetSection>
  )
}
