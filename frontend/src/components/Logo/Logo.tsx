import logo from '../../assets/pochta-russia-logo.svg'
import './Logo.scss'

interface LogoProps {
  className?: string
  product?: string
}

export default function Logo({ className = '', product = 'Премиум' }: LogoProps) {
  return (
    <span className={`product-logo ${className}`.trim()}>
      <img className="product-logo__mark" src={logo} alt="Почта России" />
      <span className="product-logo__divider" aria-hidden="true" />
      <span className="product-logo__product">{product}</span>
    </span>
  )
}
