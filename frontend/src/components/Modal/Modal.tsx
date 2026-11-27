import { useId, useLayoutEffect, useRef, type ReactNode } from 'react'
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
    element.showModal()
    return () => element.close()
  }, [isOpen])

  function dismiss() {
    dialog.current?.close()
    trigger.current?.focus()
    onClose()
  }

  if (!isOpen) return null
  return <dialog ref={dialog} className="modal" aria-labelledby={titleId}
    onCancel={event => { event.preventDefault(); dismiss() }}
    onMouseDown={event => { if (event.target === event.currentTarget) dismiss() }}>
    <div className="modal__dialog">
      <div className="modal__header">
        <h2 id={titleId}>{title}</h2>
        <Button text="Закрыть" variant="btn-outline" size="sm" onClick={dismiss} />
      </div>
      {children}
    </div>
  </dialog>
}
