import { fireEvent } from '@testing-library/react'
import { expect, it } from 'vitest'

it('tracks pointer capture ownership and releases only the captured pointer', () => {
  const first = document.createElement('div')
  const second = document.createElement('div')
  first.setPointerCapture(1)
  first.setPointerCapture(2)
  expect(first.hasPointerCapture(1)).toBe(true)
  expect(second.hasPointerCapture(1)).toBe(false)
  second.releasePointerCapture(1)
  expect(first.hasPointerCapture(1)).toBe(true)
  second.setPointerCapture(1)
  expect(first.hasPointerCapture(1)).toBe(false)
  expect(second.hasPointerCapture(1)).toBe(true)
  second.releasePointerCapture(1)
  expect(second.hasPointerCapture(1)).toBe(false)
  expect(first.hasPointerCapture(2)).toBe(true)
  first.releasePointerCapture(2)
})

it.each(['pointerup', 'pointercancel'])('releases capture after %s', (type) => {
  const element = document.createElement('div')
  document.body.append(element)
  element.setPointerCapture(1)
  const event = new Event(type, { bubbles: true })
  Object.defineProperty(event, 'pointerId', { value: 1 })
  fireEvent(element, event)
  expect(element.hasPointerCapture(1)).toBe(false)
})
