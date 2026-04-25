import { useEffect, useMemo, useState } from 'react'

const MAX_RECONNECT_MS = 15000

export const useAlertStream = (url, onMessage) => {
  const [connectionStatus, setConnectionStatus] = useState('connecting')

  const safeUrl = useMemo(() => url, [url])

  useEffect(() => {
    let socket
    let reconnectAttempt = 0
    let reconnectTimer
    let closedByUser = false

    const connect = () => {
      setConnectionStatus('connecting')
      socket = new WebSocket(safeUrl)

      socket.onopen = () => {
        reconnectAttempt = 0
        setConnectionStatus('connected')
      }

      socket.onmessage = (event) => {
        try {
          const payload = JSON.parse(event.data)
          onMessage(payload)
        } catch {
          // Ignore malformed payloads to keep stream resilient.
        }
      }

      socket.onerror = () => {
        setConnectionStatus('error')
      }

      socket.onclose = () => {
        if (closedByUser) {
          return
        }

        setConnectionStatus('reconnecting')
        reconnectAttempt += 1
        const nextDelay = Math.min(1000 * 2 ** reconnectAttempt, MAX_RECONNECT_MS)
        reconnectTimer = window.setTimeout(connect, nextDelay)
      }
    }

    connect()

    return () => {
      closedByUser = true
      if (reconnectTimer) {
        window.clearTimeout(reconnectTimer)
      }
      if (socket && socket.readyState < WebSocket.CLOSING) {
        socket.close()
      }
    }
  }, [onMessage, safeUrl])

  return connectionStatus
}
