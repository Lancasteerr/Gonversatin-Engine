// 线性图标使用 Figma 导出的轮廓，颜色跟随控件；花标单独保留双色。
const icons = import.meta.glob<string>('./assets/*.svg', {
  eager: true,
  query: '?url',
  import: 'default',
})
export function Icon({ name, size = 17 }: { name: string; size?: number }) {
  const url = icons['./assets/' + name + '.svg']
  return (
    <span
      className="icon"
      aria-hidden
      style={{ width: size, height: size, mask: 'url("' + url + '") center / contain no-repeat' }}
    />
  )
}

export function Flower({ size }: { size: number }) {
  return <span aria-hidden className="flower" style={{ width: size, height: size }} />
}
