import './App.scss'
import { Navigate, Route, Routes } from 'react-router-dom'
import UIShowcase from './pages/UIShowcase/UIShowcase'
import ForgotPassword from './pages/Auth/ForgotPassword/ForgotPassword'
import Login from './pages/Auth/Login/Login'
import Register from './pages/Auth/Register/Register'
import ResetPassword from './pages/Auth/ResetPassword/ResetPassword'

import SubscriptionPage from './pages/Subscription/Subscription'

function App() {
  return (
    <Routes>
      <Route path="/" element={<Navigate to="/auth/login" replace />} />
      <Route path="/auth/login" element={<Login />} />
      <Route path="/auth/register" element={<Register />} />
      <Route path="/auth/forgot-password" element={<ForgotPassword />} />
      <Route path="/auth/reset-password" element={<ResetPassword />} />
      <Route path="/subscription" element={<SubscriptionPage />} />
      <Route path="/ui-showcase" element={<UIShowcase />} />
      <Route path="*" element={<Navigate to="/auth/login" replace />} />
    </Routes>
  )
}

export default App
