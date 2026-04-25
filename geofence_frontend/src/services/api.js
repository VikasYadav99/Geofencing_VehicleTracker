import axios from 'axios'

const backendBaseUrl = import.meta.env.VITE_BACKEND_BASE_URL || '/api'
const alertBaseUrl = import.meta.env.VITE_ALERT_BASE_URL || '/alerts-api'

const deriveWsUrlFromAlertBase = () => {
  if (!alertBaseUrl) {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    return `${protocol}//localhost:18081/ws/alerts`
  }

  if (alertBaseUrl.startsWith('/')) {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    return `${protocol}//${window.location.host}/ws/alerts`
  }

  try {
    const parsed = new URL(alertBaseUrl)
    const wsProtocol = parsed.protocol === 'https:' ? 'wss:' : 'ws:'
    return `${wsProtocol}//${parsed.host}/ws/alerts`
  } catch {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    return `${protocol}//localhost:18081/ws/alerts`
  }
}

const backendClient = axios.create({
  baseURL: backendBaseUrl,
  headers: { 'Content-Type': 'application/json' },
})

const alertClient = axios.create({
  baseURL: alertBaseUrl,
  headers: { 'Content-Type': 'application/json' },
})

const toIsoString = (value) => {
  if (!value) {
    return new Date().toISOString()
  }
  return new Date(value).toISOString()
}

export const api = {
  getGeofences: async (category) => {
    const { data } = await backendClient.get('/geofences', {
      params: category ? { category } : undefined,
    })
    return data.geofences || []
  },

  createGeofence: async (payload) => {
    const { data } = await backendClient.post('/geofences', payload)
    return data
  },

  getVehicles: async () => {
    const { data } = await backendClient.get('/vehicles')
    return data.vehicles || []
  },

  createVehicle: async (payload) => {
    const { data } = await backendClient.post('/vehicles', payload)
    return data
  },

  updateVehicleLocation: async (payload) => {
    const requestPayload = {
      ...payload,
      timestamp: toIsoString(payload.timestamp),
    }
    const { data } = await backendClient.post('/vehicle/location', requestPayload)
    return data
  },

  getVehicleLocation: async (vehicleId) => {
    const { data } = await backendClient.get(`/vehicles/location/${vehicleId}`)
    return data
  },

  configureAlert: async (payload) => {
    const { data } = await backendClient.post('/alerts/configure', payload)
    return data
  },

  getAlerts: async (filters) => {
    const { data } = await backendClient.get('/alerts', {
      params: filters,
    })
    return data.alerts || []
  },

  getViolations: async (filters) => {
    const { data } = await backendClient.get('/violations/history', {
      params: filters,
    })
    return {
      violations: data.violations || [],
      totalCount: data.total_count || 0,
    }
  },

  getRecentRealtimeAlerts: async (limit = 50) => {
    const { data } = await alertClient.get('/alerts/recent', {
      params: { limit },
    })

    if (Array.isArray(data)) {
      return data
    }

    if (Array.isArray(data.alerts)) {
      return data.alerts
    }

    return []
  },
}

export const getWsUrl = () => {
  if (import.meta.env.VITE_ALERT_WS_URL) {
    return import.meta.env.VITE_ALERT_WS_URL
  }

  return deriveWsUrlFromAlertBase()
}
