import { useState } from 'react'
import { copyText } from '../lib/copy'

export function CopyCard({ name, text }: { name: 'Title' | 'Description'; text: string }) {
  const [copied, setCopied] = useState<boolean | null>(null)

  return (
    <div className="card copy-card">
      <h2>{name}</h2>
      <p className="copy-text">{text}</p>
      <button type="button" className="button secondary" onClick={async () => setCopied(await copyText(text))}>
        Copy {name.toLowerCase()}
      </button>
      {/* Always rendered so that screen readers announce the change. */}
      <p role="status" className="hint">
        {copied && `${name} copied.`}
      </p>
      {copied === false && <p role="alert">Could not copy. Select the text above and copy it yourself.</p>}
    </div>
  )
}
