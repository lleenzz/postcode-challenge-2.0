import { useEffect, type ReactNode } from 'react'
import Button from '../Button/Button'
import './Modal.scss'

interface ModalProps { isOpen: boolean; onClose: () => void; title: string; children: ReactNode }

export default function Modal({ isOpen, onClose, title, children }: ModalProps) {
  useEffect(() => {
    if (!isOpen) return
    const closeOnEscape = (event: KeyboardEvent) => { if (event.key === 'Escape') onClose() }
    document.addEventListener('keydown', closeOnEscape)
    return () => document.removeEventListener('keydown', closeOnEscape)
  }, [isOpen, onClose])
  if (!isOpen) return null
  return <div className="modal" role="presentation" onMouseDown={event => { if (event.target === event.currentTarget) onClose() }}><section className="modal__dialog" role="dialog" aria-modal="true" aria-labelledby="modal-title"><div className="modal__header"><h2 id="modal-title">{title}</h2><Button text="Закрыть" variant="btn-outline" size="sm" onClick={onClose} /></div>{children}</section></div>
}
