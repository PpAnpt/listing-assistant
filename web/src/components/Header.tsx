const STEPS = ['Upload', 'Review', 'Copy']

export function Header({ step }: { step: 1 | 2 | 3 }) {
  return (
    <header className="header">
      <span className="brand">Listing Assistant</span>
      <ol className="steps">
        {STEPS.map((name, index) => (
          <li key={name} aria-current={step === index + 1 ? 'step' : undefined}>
            <span className="step-number">{index + 1}</span> {name}
          </li>
        ))}
      </ol>
    </header>
  )
}
