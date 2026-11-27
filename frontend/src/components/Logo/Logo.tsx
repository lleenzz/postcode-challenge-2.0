import logo from '../../assets/pochta-russia-logo.svg'
import './Logo.scss'

interface LogoProps {
  className?: string
  product?: string
  theme?: 'light' | 'dark'
}

export default function Logo({ className = '', product = 'Премиум', theme }: LogoProps) {
  return (
    <span className={`product-logo ${theme ? `product-logo--${theme}` : ''} ${className}`.trim()}>
      <img className="product-logo__mark" src={logo} alt="Почта России" />
      <span className="product-logo__divider" aria-hidden="true" />
      <span className="product-logo__badge">{product}</span>
    </span>
  )
}
