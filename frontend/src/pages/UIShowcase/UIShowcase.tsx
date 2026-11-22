import { useState, type ReactNode } from 'react'
import Button from '../../components/Button/Button'
import Checkbox from '../../components/Checkbox/Checkbox'
import DatePicker from '../../components/DatePicker/DatePicker'
import Dropdown from '../../components/Dropdown/Dropdown'
import FAQ from '../../components/FAQ/FAQ'
import Input from '../../components/Input/Input'
import Pagination from '../../components/Pagination/Pagination'
import { Tabs } from '../../components/Tabs/Tabs'
import TextArea from '../../components/TextArea/TextArea'
import Toggle from '../../components/Toggle/Toggle'
import { AngleLeftIcon } from '../../assets/icons/AngleLeftIcon'
import { AngleRightIcon } from '../../assets/icons/AngleRightIcon'
import { BookIcon } from '../../assets/icons/BookIcon'
import { CalendarIcon } from '../../assets/icons/CalendarIcon'
import { ChartbarIcon } from '../../assets/icons/ChartbarIcon'
import { ChatIcon } from '../../assets/icons/ChatIcon'
import { CheckGreenIcon } from '../../assets/icons/CheckGreenIcon'
import { CheckIcon } from '../../assets/icons/CheckIcon'
import { ChevronDownIcon } from '../../assets/icons/ChevronDownIcon'
import { ClockIcon } from '../../assets/icons/ClockIcon'
import { CloseIcon } from '../../assets/icons/CloseIcon'
import { CompassIcon } from '../../assets/icons/CompassIcon'
import { CrossIcon } from '../../assets/icons/CrossIcon'
import { DistanceIcon } from '../../assets/icons/DistanceIcon'
import { DoubleChevronLeftIcon } from '../../assets/icons/DoubleChevronLeftIcon'
import { DoubleChevronRightIcon } from '../../assets/icons/DoubleChevronRightIcon'
import { DownloadIcon } from '../../assets/icons/DownloadIcon'
import { EllipsisIcon } from '../../assets/icons/EllipsisIcon'
import { EyeIcon } from '../../assets/icons/EyeIcon'
import { EyeOffIcon } from '../../assets/icons/EyeOffIcon'
import { FAQArrowIcon } from '../../assets/icons/FAQArrowIcon'
import { HomeIcon } from '../../assets/icons/HomeIcon'
import { LocationIcon } from '../../assets/icons/LocationIcon'
import { LoginIcon } from '../../assets/icons/LoginIcon'
import { MailIcon } from '../../assets/icons/MailIcon'
import { MenuIcon } from '../../assets/icons/MenuIcon'
import { PhoneIcon } from '../../assets/icons/PhoneIcon'
import { PlusIcon } from '../../assets/icons/PlusIcon'
import { RoutesIcon } from '../../assets/icons/RoutesIcon'
import { SearchIcon } from '../../assets/icons/SearchIcon'
import { SettingsIcon } from '../../assets/icons/SettingsIcon'
import { SuccessIcon } from '../../assets/icons/SuccessIcon'
import { TrashIcon } from '../../assets/icons/TrashIcon'
import { UserCircleIcon } from '../../assets/icons/UserCircleIcon'
import { UserIcon } from '../../assets/icons/UserIcon'
import { WarningIcon } from '../../assets/icons/WarningIcon'
import './UIShowcase.scss'

const colors = [
  ['--TWhite', '#FFFFFF'],
  ['--TBlack', '#161D26'],
  ['--TBlue', '#2772FC'],
  ['--TOrange', '#FF5500'],
  ['--TGreen', '#89AD4F'],
  ['--TPurple', '#9531A1'],
  ['--TRed', '#E21119'],
  ['--TGray', '#F7F7F7'],
] as const

const dropdownOptions = [
  { value: 'accepted', label: 'Принято', icon: <MailIcon /> },
  { value: 'returned', label: 'Возврат', icon: <RoutesIcon /> },
  { value: 'forwarded', label: 'Досыл', icon: <LocationIcon /> },
]

const iconItems: Array<{ name: string; icon: ReactNode }> = [
  { name: 'AngleLeftIcon', icon: <AngleLeftIcon /> },
  { name: 'AngleRightIcon', icon: <AngleRightIcon /> },
  { name: 'BookIcon', icon: <BookIcon /> },
  { name: 'CalendarIcon', icon: <CalendarIcon /> },
  { name: 'ChartbarIcon', icon: <ChartbarIcon /> },
  { name: 'ChatIcon', icon: <ChatIcon /> },
  { name: 'CheckGreenIcon', icon: <CheckGreenIcon /> },
  { name: 'CheckIcon', icon: <CheckIcon /> },
  { name: 'ChevronDownIcon', icon: <ChevronDownIcon /> },
  { name: 'ClockIcon', icon: <ClockIcon /> },
  { name: 'CloseIcon', icon: <CloseIcon /> },
  { name: 'CompassIcon', icon: <CompassIcon /> },
  { name: 'CrossIcon', icon: <CrossIcon /> },
  { name: 'DistanceIcon', icon: <DistanceIcon /> },
  { name: 'DoubleChevronLeftIcon', icon: <DoubleChevronLeftIcon /> },
  { name: 'DoubleChevronRightIcon', icon: <DoubleChevronRightIcon /> },
  { name: 'DownloadIcon', icon: <DownloadIcon /> },
  { name: 'EllipsisIcon', icon: <EllipsisIcon /> },
  { name: 'EyeIcon', icon: <EyeIcon /> },
  { name: 'EyeOffIcon', icon: <EyeOffIcon /> },
  { name: 'FAQArrowIcon', icon: <FAQArrowIcon /> },
  { name: 'HomeIcon', icon: <HomeIcon /> },
  { name: 'LocationIcon', icon: <LocationIcon /> },
  { name: 'LoginIcon', icon: <LoginIcon /> },
  { name: 'MailIcon', icon: <MailIcon /> },
  { name: 'MenuIcon', icon: <MenuIcon /> },
  { name: 'PhoneIcon', icon: <PhoneIcon /> },
  { name: 'PlusIcon', icon: <PlusIcon /> },
  { name: 'RoutesIcon', icon: <RoutesIcon /> },
  { name: 'SearchIcon', icon: <SearchIcon /> },
  { name: 'SettingsIcon', icon: <SettingsIcon /> },
  { name: 'SuccessIcon', icon: <SuccessIcon /> },
  { name: 'TrashIcon', icon: <TrashIcon /> },
  { name: 'UserCircleIcon', icon: <UserCircleIcon /> },
  { name: 'UserIcon', icon: <UserIcon /> },
  { name: 'WarningIcon', icon: <WarningIcon /> },
]

function Section({ title, description, children }: { title: string; description?: string; children: ReactNode }) {
  return (
    <section className="showcase-section">
      <div className="showcase-section__heading">
        <h2>{title}</h2>
        {description && <p>{description}</p>}
      </div>
      {children}
    </section>
  )
}

function UIShowcase() {
  const [checked, setChecked] = useState(true)
  const [toggleValue, setToggleValue] = useState(false)
  const [selectedDate, setSelectedDate] = useState<Date | null>(new Date(2026, 10, 20))
  const [activeTab, setActiveTab] = useState('accepted')
  const [page, setPage] = useState(3)

  return (
    <main className="ui-showcase">
      <header className="ui-showcase__hero">
        <p className="ui-showcase__eyebrow">PostCode Challenge 2.0</p>
        <h1>UI Showcase</h1>
        <p>Временная страница для проверки базовых компонентов, токенов и иконок.</p>
      </header>

      <div className="ui-showcase__content">
        <Section title="Цвета" description="CSS-переменные из App.scss">
          <div className="color-grid">
            {colors.map(([name, hex]) => (
              <div className="color-card" key={name}>
                <span className="color-card__swatch" style={{ backgroundColor: `var(${name})` }} />
                <strong>{name}</strong>
                <code>{hex}</code>
              </div>
            ))}
          </div>
        </Section>

        <Section title="Типографика" description="Montserrat и глобальная шкала заголовков">
          <div className="typography-sample">
            <h1>Заголовок H1</h1>
            <h2>Заголовок H2</h2>
            <h3>Заголовок H3</h3>
            <h4>Заголовок H4</h4>
            <p>Обычный текст: отправление принято, направление определено автоматически.</p>
          </div>
        </Section>

        <Section title="Button" description="Размеры, варианты и disabled-состояние">
          <div className="showcase-row">
            <Button text="Основная" variant="btn-blue" icon={<PlusIcon />} />
            <Button text="Контурная" variant="btn-outline" size="sm" />
            <Button text="Тёмная" variant="btn-black" />
            <Button text="Недоступна" variant="btn-blue" disabled />
          </div>
        </Section>

        <Section title="Input" description="Варианты полей, состояние ошибки и маска телефона">
          <div className="showcase-form-grid">
            <Input label="Идентификатор" placeholder="Введите номер" leftIcon={<SearchIcon />} />
            <Input label="Пароль" type="password" placeholder="Введите пароль" variant="filled" />
            <Input label="Телефон" type="tel" inputSize="md" />
            <Input label="Ошибка" placeholder="Некорректные данные" error="Проверьте идентификатор" variant="line" />
            <Input label="Недоступно" placeholder="Поле заблокировано" disabled />
          </div>
        </Section>

        <Section title="Checkbox и Toggle" description="Контролируемые интерактивные состояния">
          <div className="showcase-row">
            <Checkbox label="Выбрано" checked={checked} onChange={(event) => setChecked(event.target.checked)} />
            <Checkbox label="Ошибка" error defaultChecked />
            <Checkbox label="Недоступно" disabled />
            <Toggle checked={toggleValue} onChange={setToggleValue} id="showcase-toggle" />
          </div>
        </Section>

        <Section title="Dropdown" description="Варианты, выбранное значение, ошибка и disabled-состояние">
          <div className="showcase-form-grid showcase-form-grid--dropdowns">
            <Dropdown options={dropdownOptions} defaultValue="accepted" />
            <Dropdown options={dropdownOptions} placeholder="Выберите статус" variant="blue-outline" size="md" />
            <Dropdown options={dropdownOptions} placeholder="Ошибка" error />
            <Dropdown options={dropdownOptions} placeholder="Недоступно" disabled />
          </div>
        </Section>

        <Section title="DatePicker" description="Выбор даты, ограничение доступных дат и disabled-состояние">
          <div className="showcase-form-grid showcase-form-grid--dates">
            <DatePicker value={selectedDate} onChange={setSelectedDate} />
            <DatePicker placeholder="Дата отправления" minDate={new Date(2025, 0, 1)} />
            <DatePicker value={new Date(2026, 0, 1)} disabled />
          </div>
        </Section>

        <Section title="TextArea" description="Поле для комментария оператора">
          <div className="showcase-form-grid">
            <TextArea placeholder="Комментарий к отправлению" aria-label="Комментарий к отправлению" />
            <TextArea value="Недоступное поле" disabled aria-label="Недоступное поле" />
          </div>
        </Section>

        <Section title="Tabs и Pagination" description="Навигационные компоненты">
          <div className="showcase-stack">
            <Tabs
              items={[
                { id: 'accepted', label: 'Принятые' },
                { id: 'returned', label: 'Возвратные' },
                { id: 'forwarded', label: 'Досланные' },
              ]}
              activeTab={activeTab}
              onChange={setActiveTab}
            />
            <Pagination currentPage={page} totalPages={12} onPageChange={setPage} />
            <Pagination currentPage={1} totalPages={3} onPageChange={() => undefined} />
          </div>
        </Section>

        <Section title="FAQ" description="Раскрывающееся содержимое и варианты фона">
          <div className="showcase-stack">
            <FAQ />
            <FAQ variant="gray" />
          </div>
        </Section>

        <Section title="Иконки" description="Все оставшиеся SVG-иконки из src/assets/icons">
          <div className="icon-grid">
            {iconItems.map(({ name, icon }) => (
              <div className="icon-card" key={name}>
                <span className="icon-card__preview">{icon}</span>
                <code>{name}</code>
              </div>
            ))}
          </div>
        </Section>
      </div>
    </main>
  )
}

export default UIShowcase
