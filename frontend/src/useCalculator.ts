import { useEffect, useReducer } from 'react'
import { calculate } from './api'
import { initialState, reducer } from './calculatorState'

/** Connects the pure state machine to the backend. */
export function useCalculator() {
  const [state, dispatch] = useReducer(reducer, initialState)
  const { pending } = state

  useEffect(() => {
    if (!pending) return
    const controller = new AbortController()
    calculate(pending.request, controller.signal).then(
      (result) => {
        if (!controller.signal.aborted) dispatch({ type: 'succeeded', result })
      },
      (error: Error) => {
        if (!controller.signal.aborted) dispatch({ type: 'failed', message: error.message })
      },
    )
    return () => controller.abort()
  }, [pending])

  return { state, dispatch }
}
