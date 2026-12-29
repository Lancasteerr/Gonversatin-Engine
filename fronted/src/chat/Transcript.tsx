import { Copy } from '../Copy'
import { Markdown, ToolResults } from './Markdown'
import { useReading } from './useReading'
import { Icon, Flower } from '../Icon'
import { type Turn } from '../api'
import { type Session } from './session'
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
  violet,
  turn,
  waiting,
  refresh,
}: {
  violet: boolean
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
              {violet && <Flower size={20} />}
              Thinking…
            </>
          ) : (
            <>
              No reply yet.<button onClick={refresh}>Refresh</button>
            </>
          )}
        </div>
      ) : (
        <div className={s.reply} data-violet={violet}>
          {violet ? <Flower size={32} /> : <Icon name="chats" size={32} />}
          <div>
            <strong>{violet ? 'Violet' : 'Assistant'}</strong>
            {!!turn.tools?.length && <ToolResults items={turn.tools} />}
            <Markdown text={turn.reply} violet={violet} />
            <div className={s.copy}>
              <Copy value={turn.reply} label="Copy reply" />
            </div>
          </div>
        </div>
      )}
    </article>
  )
}

// 只接收当前会话与读取动作，避免个人助手误触发普通历史列表刷新。
interface Props {
  id: string
  session: Session
  violet?: boolean
  load: (older?: boolean) => void
  refreshList?: () => void
}

export function Transcript({ id, session, violet = false, load, refreshList }: Props) {
  const { turns, local, error, loadError, loading, waiting } = session
  const reading = useReading(id, session, () => load(true))
  const refresh = () => load()
  const unknown = refreshList && !waiting && !error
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
          <Exchange violet={violet} key={t.seq} turn={t} waiting={false} refresh={refresh} />
        ))}
        {local && <Exchange violet={violet} turn={local} waiting={!!waiting} refresh={refresh} />}
        {(error || loadError || unknown) && (
          <div className="notice" role="status">
            {loadError || error}
            {!refreshList ? (
              <button disabled={loading} onClick={refresh}>
                Refresh
              </button>
            ) : (
              <>
                Check recent chats to find your message.
                <button onClick={refreshList}>Refresh</button>
              </>
            )}
          </div>
        )}
      </div>
    </div>
  )
}
