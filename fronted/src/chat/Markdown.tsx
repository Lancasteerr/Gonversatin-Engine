import { memo } from 'react'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { Copy } from '../Copy'
import { Icon } from '../Icon'
import type { ToolResult } from '../api'
import chat from './Chat.module.css'
import s from './Markdown.module.css'

// 原始 HTML、远端图片与交互控件不在文本对话范围内。
export const Markdown = memo(function Markdown({
  text,
  violet,
}: {
  text: string
  violet?: boolean
}) {
  return (
    <div className={s.prose + (violet ? ' ' + chat.bubbles : '')}>
      <ReactMarkdown
        skipHtml
        remarkPlugins={[remarkGfm]}
        disallowedElements={['img', 'input']}
        components={{
          a: ({ href, children }) => (
            <a href={href} target="_blank" rel="noreferrer">
              {children}
            </a>
          ),
          pre: ({ node, children }) => {
            const code = node?.children[0]
            const raw = code?.type === 'element' ? code.children[0] : undefined
            const content = raw?.type === 'text' ? raw.value.replace(/\n$/, '') : ''
            const lang =
              code?.type === 'element'
                ? String(code.properties.className ?? '').replace(/^language-/, '')
                : ''
            return (
              <section className={s.code}>
                <header>
                  {lang || 'Code'}
                  <Copy label="Copy code" value={content} />
                </header>
                <pre>{children}</pre>
              </section>
            )
          },
          table: ({ children }) => (
            <div className={s.table}>
              <table>{children}</table>
            </div>
          ),
        }}
      >
        {text}
      </ReactMarkdown>
    </div>
  )
})

const labels = { succeeded: 'Completed', failed: 'Failed', unconfirmed: 'Unconfirmed' }
export function ToolResults({ items }: { items: ToolResult[] }) {
  return (
    <details className={s.tools}>
      <summary>
        <Icon name="chev" size={18} />
        Used {items.length} {items.length === 1 ? 'tool' : 'tools'}
      </summary>
      {items.map((item, i) => (
        <div key={i}>
          {item.name}
          <span data-result={item.status}>{labels[item.status]}</span>
        </div>
      ))}
    </details>
  )
}
