import { api } from '../api'
import { Icon } from '../Icon'
import { Copy } from '../Copy'
import { useResource } from '../useResource'
import s from './Workspace.module.css'

// 只展示已发布的快照，刷新不会启动记忆整理。
export function Memory() {
  const { data, loading, failed, retry } = useResource(api.memory)
  const json = JSON.stringify(data, null, 2)
  return (
    <section className={s.page}>
      <div className={s.title}>
        <h1>Memory</h1>
        <button className="action" disabled={loading} onClick={retry}>
          <Icon name="refresh" size={16} />
          Refresh
        </button>
        {!!data?.length && <Copy value={json} showLabel />}
      </div>
      <p>What Violet remembers across conversations.</p>
      <LoadStatus {...{ loading, failed, retry }} name="memory" />
      {data?.length === 0 && <div className={s.empty}>No saved memories yet.</div>}
      {!!data?.length && (
        <div className={s.snapshot} tabIndex={0}>
          <pre aria-hidden>
            {json
              .split('\n')
              .map((_, i) => i + 1)
              .join('\n')}
          </pre>
          <pre>{json}</pre>
        </div>
      )}
    </section>
  )
}

export function Tools() {
  const { data, loading, failed, retry } = useResource(api.tools)
  return (
    <section className={s.page}>
      <h1>Tools</h1>
      <p>Tools Violet can use during a conversation.</p>
      <LoadStatus {...{ loading, failed, retry }} name="tools" />
      {data?.length === 0 && <div className={s.empty}>No tools available.</div>}
      {data?.map((item) => (
        <article className={s.tool} key={item.name}>
          <div>
            <Icon name={item.name === 'multiply' ? 'calc' : 'tools'} size={22} />
          </div>
          <section>
            <h3>{item.name}</h3>
            <p>{item.description}</p>
          </section>
        </article>
      ))}
    </section>
  )
}

// 各辅助页局部恢复，保留已经加载的内容。
export function LoadStatus({
  loading,
  failed,
  retry,
  name,
}: {
  loading: boolean
  failed: boolean
  retry: () => void
  name: string
}) {
  if (loading)
    return (
      <div role="status" className="notice">
        Loading {name}…
      </div>
    )
  return failed ? (
    <div role="alert" className="notice">
      Couldn’t load {name}.<button onClick={retry}>Try again</button>
    </div>
  ) : null
}
