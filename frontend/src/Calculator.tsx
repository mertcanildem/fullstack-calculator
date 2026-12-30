import { useEffect } from 'react'
import { displayText, expressionText } from './calculatorState'
import { KEYS } from './keys'
import { useCalculator } from './useCalculator'

export function Calculator() {
  const { state, dispatch } = useCalculator()

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.ctrlKey || event.metaKey || event.altKey) return
      // Enter on a key reached with Tab presses that key, as on any button.
      if (event.key === 'Enter' && event.target instanceof HTMLButtonElement) return
      const key = KEYS.find(({ shortcuts }) => shortcuts.includes(event.key))
      if (!key) return
      event.preventDefault()
      dispatch(key.action)
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [dispatch])

  const display = displayText(state)

  return (
    <main className="calculator">
      <h1 className="visually-hidden">Calculator</h1>
      <section className="screen" aria-label="Display" aria-busy={state.pending !== null}>
        <p className="expression">
          <bdi dir="ltr">{expressionText(state)}</bdi>
        </p>
        <output className="value" data-long={display.length > 11 || undefined}>
          {display}
        </output>
        <p className="error" role="alert">
          {state.error}
        </p>
      </section>
      <div className="keypad">
        {KEYS.map(({ face, label, action, kind }) => (
          <button
            key={label}
            type="button"
            className={`key key-${kind}`}
            aria-label={label}
            // Keep the mouse from moving focus here, so Enter still means equals.
            onMouseDown={(event) => event.preventDefault()}
            onClick={() => dispatch(action)}
          >
            {face}
          </button>
        ))}
      </div>
    </main>
  )
}
