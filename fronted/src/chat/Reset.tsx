import { useRef, useSyncExternalStore } from 'react'
import { Icon } from '../Icon'
import type { VioletSession } from './violetSession'
import s from './Reset.module.css'

// 使用原生模态框约束键盘焦点，取消和 Escape 都不发请求。
export function Reset({ store }: { store: VioletSession }) {
  const dialog = useRef<HTMLDialogElement>(null)
  const session = useSyncExternalStore(store.subscribe, store.snapshot)
  const key = store.key
  return (
    <>
      <button
        className={'iconButton ' + s.reset}
        aria-label="Reset conversation"
        title="Reset conversation"
        disabled={!session.loaded || session.waiting || session.resetting}
        onClick={() => dialog.current?.showModal()}
      >
        <Icon name="reset" size={18} />
      </button>
      <dialog
        key={key}
        ref={dialog}
        className={s.dialog}
        aria-labelledby="reset-title"
        aria-describedby="reset-description"
        onKeyDown={(event) => event.stopPropagation()}
      >
        <h2 id="reset-title">Reset conversation?</h2>
        <p id="reset-description">
          You won’t be able to recover this conversation or its draft in the app. Shared long-term
          memory will be kept.
        </p>
        <div>
          <button className="action" onClick={() => dialog.current?.close()}>
            Cancel
          </button>
          <button
            className="action"
            onClick={() => {
              dialog.current?.close()
              void store.reset(key)
            }}
          >
            Reset
          </button>
        </div>
      </dialog>
    </>
  )
}
