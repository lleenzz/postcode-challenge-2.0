import { useId, useLayoutEffect, useRef, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import Button from '../Button/Button'
import './Modal.scss'

interface ModalProps { isOpen: boolean; onClose: () => void; title: string; children: ReactNode }

export default function Modal({ isOpen, onClose, title, children }: ModalProps) {
  const dialog = useRef<HTMLDialogElement>(null)
  const trigger = useRef<HTMLElement | null>(null)
  const titleId = useId()

  useLayoutEffect(() => {
    const element = dialog.current
    if (!isOpen || !element) return
    trigger.current = document.activeElement instanceof HTMLElement ? document.activeElement : null
    if (!element.open) element.showModal()
    return () => {
      if (element.open) element.close()
    }
  }, [isOpen])

  function dismiss() {
    if (dialog.current?.open) dialog.current.close()
    trigger.current?.focus()
    onClose()
  }

  if (!isOpen) return null
  return createPortal(
    <dialog ref={dialog} className="modal" aria-labelledby={titleId}
      onCancel={event => { event.preventDefault(); dismiss() }}
      onMouseDown={event => { if (event.target === event.currentTarget) dismiss() }}>
      <div className="modal__dialog">
        <div className="modal__header">
          <h2 id={titleId}>{title}</h2>
          <Button text="Закрыть" variant="btn-outline" size="sm" onClick={dismiss} />
        </div>
        {children}
      </div>
    </dialog>,
    document.body,
  )
}
