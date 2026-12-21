import { Copy } from '../Copy'
import { Markdown, ToolResults } from './Markdown'
import { useReading } from './useReading'
import { Icon, Flower } from '../Icon'
import { type Turn } from '../api'
import { Conversations, isSaved } from './session'
import s from './Chat.module.css'

const timestamp = (date: string) => {
  const d = new Date(date)
  return (
    d.toLocaleDateString('en-US', { month: 'long', day: 'numeric' }) +
    ' · ' +
    d.toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' })
  )
}

// 历史中没有最终回复时不能推断仍在执行，只有本地请求显示等待状态。
function Exchange({
  turn,
  waiting,
  refresh,
}: {
  turn: Turn
  waiting: boolean
  refresh: () => void
}) {
  return (
    <article className={s.turn} data-seq={turn.seq}>
      <time dateTime={turn.created_at}>{timestamp(turn.created_at)}</time>
      <div className={s.user}>{turn.user}</div>
      {turn.reply === null && !!turn.tools?.length && <ToolResults items={turn.tools} />}
      {turn.reply === null ? (
        <div className="notice">
          {waiting ? (
            <>
              <Flower size={20} />
              Thinking…
            </>
          ) : (
            <>
              No reply yet.<button onClick={refresh}>Refresh</button>
            </>
          )}
        </div>
      ) : (
        <div className={s.reply}>
          <Flower size={32} />
          <div>
            <strong>Violet</strong>
            {!!turn.tools?.length && <ToolResults items={turn.tools} />}
            <Markdown text={turn.reply} />
            <div className={s.copy}>
              <Copy value={turn.reply} label="Copy reply" />
            </div>
          </div>
        </div>
      )}
    </article>
  )
}

export function Transcript({ store, id }: { store: Conversations; id: string }) {
  const session = store.get(id)
  const { turns, local, error, loadError, loading, waiting } = session
  const reading = useReading(store, id)
  const refresh = () => void store.load(id)
  const unknown = !isSaved(id) && !waiting && !error
  return (
    <div
      className={s.scroll}
      ref={reading.view}
      onScroll={reading.scroll}
      role="log"
      aria-label="Messages"
    >
      <div className={s.reading}>
        {reading.jump && (
          <button className={s.jump} aria-label="Jump to latest" onClick={reading.bottom}>
            <Icon name="send" />
          </button>
        )}
        {loading && !turns.length && !local && <p className="notice">Loading messages…</p>}
        {turns.map((t) => (
          <Exchange key={t.seq} turn={t} waiting={false} refresh={refresh} />
        ))}
        {local && <Exchange turn={local} waiting={!!waiting} refresh={refresh} />}
        {(error || loadError || unknown) && (
          <div className="notice" role="status">
            {loadError || error}
            {isSaved(id) ? (
              <button disabled={loading} onClick={refresh}>
                Refresh
              </button>
            ) : (
              <>
                Check recent chats to find your message.
                <button onClick={() => store.refreshList()}>Refresh</button>
              </>
            )}
          </div>
        )}
      </div>
    </div>
  )
}
