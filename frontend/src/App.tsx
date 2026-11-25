import './App.scss'
import { Route, Routes } from 'react-router-dom'
import UIShowcase from './pages/UIShowcase/UIShowcase'
import ForgotPassword from './pages/Auth/ForgotPassword/ForgotPassword'
import Login from './pages/Auth/Login/Login'
import Register from './pages/Auth/Register/Register'
import ResetPassword from './pages/Auth/ResetPassword/ResetPassword'
import ProtectedRoute from './components/routing/ProtectedRoute'
import Landing from './pages/Landing/Landing'
import Calculator from './pages/Calculator/Calculator'
import Profile from './pages/Profile/Profile'
import ProfileOverview from './pages/Profile/Overview/Overview'
import Subscription from './pages/Profile/Subscription/Subscription'
import Benefits from './pages/Profile/Benefits/Benefits'
import History from './pages/Profile/History/History'
import Payments from './pages/Profile/Payments/Payments'
import Settings from './pages/Profile/Settings/Settings'
import Business from './pages/Business/Business'
import BusinessOverview from './pages/Business/Overview/Overview'
import BusinessSubscription from './pages/Business/Subscription/Subscription'
import Company from './pages/Business/Company/Company'
import Employees from './pages/Business/Employees/Employees'
import Limits from './pages/Business/Limits/Limits'
import Invoices from './pages/Business/Invoices/Invoices'
import Reports from './pages/Business/Reports/Reports'
import BusinessSettings from './pages/Business/Settings/Settings'
import NotFound from './pages/NotFound/NotFound'

import SubscriptionPage from './pages/Subscription/Subscription'

function App() {
  return (
    <Routes>
      <Route path="/" element={<Landing />} />
      <Route path="/calculator" element={<Calculator />} />
      <Route path="/auth/login" element={<Login />} />
      <Route path="/auth/register" element={<Register />} />
      <Route path="/auth/forgot-password" element={<ForgotPassword />} />
      <Route path="/auth/reset-password" element={<ResetPassword />} />
      <Route path="/subscription" element={<SubscriptionPage />} />
      <Route path="/ui-showcase" element={<UIShowcase />} />
      <Route path="/profile" element={<ProtectedRoute><Profile /></ProtectedRoute>}>
        <Route index element={<ProfileOverview />} />
        <Route path="subscription" element={<Subscription />} />
        <Route path="benefits" element={<Benefits />} />
        <Route path="history" element={<History />} />
        <Route path="payments" element={<Payments />} />
        <Route path="settings" element={<Settings />} />
      </Route>
      <Route path="/business" element={<ProtectedRoute><Business /></ProtectedRoute>}>
        <Route index element={<BusinessOverview />} />
        <Route path="subscription" element={<BusinessSubscription />} />
        <Route path="company" element={<Company />} />
        <Route path="employees" element={<Employees />} />
        <Route path="limits" element={<Limits />} />
        <Route path="invoices" element={<Invoices />} />
        <Route path="reports" element={<Reports />} />
        <Route path="settings" element={<BusinessSettings />} />
      </Route>
      <Route path="*" element={<NotFound />} />
    </Routes>
  )
}

export default App
