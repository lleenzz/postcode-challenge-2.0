import './App.scss'
import { lazy, Suspense } from 'react'
import { Route, Routes } from 'react-router-dom'
import ProtectedRoute from './components/routing/ProtectedRoute'
import Landing from './pages/Landing/Landing'
import Calculator from './pages/Calculator/Calculator'

const TariffCalculator = lazy(() => import('./pages/Calculator/TariffCalculator'))
const TariffCheckout = lazy(() => import('./pages/shared/TariffCheckout/TariffCheckout'))
const UIShowcase = lazy(() => import('./pages/UIShowcase/UIShowcase'))
const ForgotPassword = lazy(() => import('./pages/Auth/ForgotPassword/ForgotPassword'))
const Login = lazy(() => import('./pages/Auth/Login/Login'))
const Register = lazy(() => import('./pages/Auth/Register/Register'))
const ResetPassword = lazy(() => import('./pages/Auth/ResetPassword/ResetPassword'))
const Terms = lazy(() => import('./pages/Landing/Terms'))
const TariffDetail = lazy(() => import('./pages/TariffDetail/TariffDetail'))
const DemandMetrics = lazy(() => import('./pages/Landing/DemandMetrics'))
const Profile = lazy(() => import('./pages/Profile/Profile'))
const ProfileOverview = lazy(() => import('./pages/Profile/Overview/Overview'))
const Cashback = lazy(() => import("./pages/Profile/Cashback"))
const Subscription = lazy(() => import('./pages/Profile/Subscription/Subscription'))
const Benefits = lazy(() => import('./pages/Profile/Benefits/Benefits'))
const History = lazy(() => import('./pages/Profile/History/History'))
const Payments = lazy(() => import('./pages/Profile/Payments/Payments'))
const Settings = lazy(() => import('./pages/Profile/Settings/Settings'))
const Business = lazy(() => import('./pages/Business/Business'))
const BusinessOverview = lazy(() => import('./pages/Business/Overview/Overview'))
const BusinessSubscription = lazy(() => import('./pages/Business/Subscription/Subscription'))
const Company = lazy(() => import('./pages/Business/Company/Company'))
const Employees = lazy(() => import('./pages/Business/Employees/Employees'))
const Limits = lazy(() => import('./pages/Business/Limits/Limits'))
const Invoices = lazy(() => import('./pages/Business/Invoices/Invoices'))
const Reports = lazy(() => import('./pages/Business/Reports/Reports'))
const BusinessSettings = lazy(() => import('./pages/Business/Settings/Settings'))
const NotFound = lazy(() => import('./pages/NotFound/NotFound'))

function App() {
  return (
    <Suspense fallback={<main className="container-page" role="status">Загружаем страницу…</main>}>
      <Routes>
        <Route path="/" element={<Landing />} />
        <Route path="/plans/:planSlug" element={<TariffDetail />} />
        <Route path="/terms" element={<Terms />} />
        <Route path="/admin/demand" element={<ProtectedRoute><DemandMetrics /></ProtectedRoute>} />
        <Route path="/calculator" element={<Calculator />} />
        <Route path="/calculator/versioned" element={<TariffCalculator />} />
        <Route path="/auth/login" element={<Login />} />
        <Route path="/auth/register" element={<Register />} />
        <Route path="/auth/forgot-password" element={<ForgotPassword />} />
        <Route path="/auth/reset-password" element={<ResetPassword />} />
        <Route path="/ui-showcase" element={<UIShowcase />} />
        <Route path="/profile" element={<ProtectedRoute><Profile /></ProtectedRoute>}>
          <Route index element={<ProfileOverview />} />
          <Route path="subscription" element={<Subscription />} />
          <Route path="subscription/versioned" element={<TariffCheckout />} />
          <Route path="benefits" element={<Benefits />} />
          <Route path="bonuses" element={<Benefits />} />
          <Route path="cashback" element={<Cashback />} />
          <Route path="history" element={<History />} />
          <Route path="payments" element={<Payments />} />
          <Route path="settings" element={<Settings />} />
        </Route>
        <Route path="/business" element={<ProtectedRoute><Business /></ProtectedRoute>}>
          <Route index element={<BusinessOverview />} />
          <Route path="subscription" element={<BusinessSubscription />} />
          <Route path="subscription/versioned" element={<TariffCheckout business />} />
          <Route path="company" element={<Company />} />
          <Route path="employees" element={<Employees />} />
          <Route path="limits" element={<Limits />} />
          <Route path="invoices" element={<Invoices />} />
          <Route path="reports" element={<Reports />} />
          <Route path="settings" element={<BusinessSettings />} />
        </Route>
        <Route path="*" element={<NotFound />} />
      </Routes>
    </Suspense>
  )
}
export default App
