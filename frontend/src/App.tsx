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
import Subscription from './pages/Profile/Subscription/Subscription'
import Benefits from './pages/Profile/Benefits/Benefits'
import History from './pages/Profile/History/History'
import Payments from './pages/Profile/Payments/Payments'
import Settings from './pages/Profile/Settings/Settings'
import Business from './pages/Business/Business'
import BusinessSubscription from './pages/Business/Subscription/Subscription'
import Company from './pages/Business/Company/Company'
import Employees from './pages/Business/Employees/Employees'
import Limits from './pages/Business/Limits/Limits'
import Invoices from './pages/Business/Invoices/Invoices'
import Reports from './pages/Business/Reports/Reports'
import BusinessSettings from './pages/Business/Settings/Settings'
import NotFound from './pages/NotFound/NotFound'

function App() {
  return (
    <Routes>
      <Route path="/" element={<Landing />} />
      <Route path="/calculator" element={<Calculator />} />
      <Route path="/auth/login" element={<Login />} />
      <Route path="/auth/register" element={<Register />} />
      <Route path="/auth/forgot-password" element={<ForgotPassword />} />
      <Route path="/auth/reset-password" element={<ResetPassword />} />
      <Route path="/ui-showcase" element={<UIShowcase />} />
      <Route path="/profile" element={<ProtectedRoute><Profile /></ProtectedRoute>} />
      <Route path="/profile/subscription" element={<ProtectedRoute><Subscription /></ProtectedRoute>} />
      <Route path="/profile/benefits" element={<ProtectedRoute><Benefits /></ProtectedRoute>} />
      <Route path="/profile/history" element={<ProtectedRoute><History /></ProtectedRoute>} />
      <Route path="/profile/payments" element={<ProtectedRoute><Payments /></ProtectedRoute>} />
      <Route path="/profile/settings" element={<ProtectedRoute><Settings /></ProtectedRoute>} />
      <Route path="/business" element={<ProtectedRoute><Business /></ProtectedRoute>} />
      <Route path="/business/subscription" element={<ProtectedRoute><BusinessSubscription /></ProtectedRoute>} />
      <Route path="/business/company" element={<ProtectedRoute><Company /></ProtectedRoute>} />
      <Route path="/business/employees" element={<ProtectedRoute><Employees /></ProtectedRoute>} />
      <Route path="/business/limits" element={<ProtectedRoute><Limits /></ProtectedRoute>} />
      <Route path="/business/invoices" element={<ProtectedRoute><Invoices /></ProtectedRoute>} />
      <Route path="/business/reports" element={<ProtectedRoute><Reports /></ProtectedRoute>} />
      <Route path="/business/settings" element={<ProtectedRoute><BusinessSettings /></ProtectedRoute>} />
      <Route path="*" element={<NotFound />} />
    </Routes>
  )
}

export default App
