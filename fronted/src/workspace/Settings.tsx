import { type Settings as Engine } from '../api'
import { type useTheme } from '../theme'
import { type useResource } from '../useResource'
import { LoadStatus } from './Workspace'
import { Flower } from '../Icon'
import s from './Workspace.module.css'

// 缩略图随各自的主题着色，不受当前主题影响。
function Preview({ dark = false }: { dark?: boolean }) {
  return (
    <span aria-hidden className={s.preview} data-dark={dark}>
      <span className={s.miniSide}>
        <i />
        <i />
        <i />
        <i />
        <i />
      </span>
      <span className={s.miniChat}>
        <Flower size={20} />
        <i />
        <i />
      </span>
    </span>
  )
}

interface Props extends ReturnType<typeof useTheme> {
  settings: ReturnType<typeof useResource<Engine>>
}
export function Settings({ theme, setTheme, settings }: Props) {
  const info = settings.data
  return (
    <section className={s.page}>
      <h1>Settings</h1>
      <h2>Appearance</h2>
      <div className={s.themes}>
        {(['Light', 'Dark', 'System'] as const).map((name) => (
          <label key={name}>
            <span className={s.sample}>
              <Preview dark={name === 'Dark'} />
              {name === 'System' && <Preview dark />}
            </span>
            {name}
            <input
              type="radio"
              name="appearance"
              checked={theme === name}
              onChange={() => setTheme(name)}
            />
          </label>
        ))}
      </div>
      <h2>Engine</h2>
      <LoadStatus {...settings} name="settings" />
      {info && (
        <dl>
          <dt>Model</dt>
          <dd>{info.model}</dd>
          <dt>Time zone</dt>
          <dd>{info.timezone}</dd>
          <dt>Input limit</dt>
          <dd>{info.input_bytes.toLocaleString('en-US')} bytes</dd>
        </dl>
      )}
    </section>
  )
}
