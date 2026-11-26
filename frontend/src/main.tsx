import '@fontsource-variable/golos-text'
import './tailwind.css'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import App from './App'
import Consultation from './components/Consultation/Consultation'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'

const queryClient = new QueryClient()

createRoot(document.getElementById('app')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <App />
        <Consultation />
      </BrowserRouter>
    </QueryClientProvider>
  </StrictMode>,
)
