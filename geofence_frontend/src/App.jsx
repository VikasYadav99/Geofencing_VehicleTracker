import { useCallback, useEffect, useMemo, useState } from 'react'
import { CircleMarker, MapContainer, Polygon, TileLayer, Tooltip, useMapEvents } from 'react-leaflet'
import dayjs from 'dayjs'
import toast, { Toaster } from 'react-hot-toast'
import { api, getWsUrl } from './services/api'
import { useAlertStream } from './hooks/useAlertStream'
import './App.css'

const categories = ['delivery_zone', 'restricted_zone', 'toll_zone', 'customer_area']
const eventTypes = ['entry', 'exit', 'both']
const vehicleTypes = ['truck', 'car', 'bike', 'van', 'bus', 'motorcycle']
const defaultCenter = [20.5937, 78.9629]

function MapClickHandler({ onSelectPoint }) {
  useMapEvents({
    click(event) {
      onSelectPoint([event.latlng.lat, event.latlng.lng])
    },
  })

  return null
}

const isSamePoint = (a, b) => a[0] === b[0] && a[1] === b[1]

const normalizePolygon = (points) => {
  if (points.length < 3) {
    return points
  }

  const first = points[0]
  const last = points[points.length - 1]

  if (isSamePoint(first, last)) {
    return points
  }

  return [...points, first]
}

function App() {
  const [geofences, setGeofences] = useState([])
  const [vehicles, setVehicles] = useState([])
  const [alertRules, setAlertRules] = useState([])
  const [violations, setViolations] = useState([])
  const [violationsTotal, setViolationsTotal] = useState(0)
  const [liveAlerts, setLiveAlerts] = useState([])
  const [vehicleLocationsById, setVehicleLocationsById] = useState({})

  const [activeMapMode, setActiveMapMode] = useState('geofence')
  const [activeCategoryFilter, setActiveCategoryFilter] = useState('')
  const [selectedVehicleStatus, setSelectedVehicleStatus] = useState(null)
  const [isRefreshing, setIsRefreshing] = useState(false)

  const [geofenceForm, setGeofenceForm] = useState({
    name: '',
    description: '',
    category: 'delivery_zone',
  })
  const [geofenceDraftPoints, setGeofenceDraftPoints] = useState([])

  const [vehicleForm, setVehicleForm] = useState({
    vehicle_number: '',
    driver_name: '',
    vehicle_type: 'truck',
    phone: '',
  })

  const [locationForm, setLocationForm] = useState({
    vehicle_id: '',
    latitude: '',
    longitude: '',
    timestamp: dayjs().format('YYYY-MM-DDTHH:mm'),
  })

  const [alertConfigForm, setAlertConfigForm] = useState({
    geofence_id: '',
    vehicle_id: '',
    event_type: 'both',
  })

  const [violationFilters, setViolationFilters] = useState({
    vehicle_id: '',
    geofence_id: '',
    start_date: '',
    end_date: '',
    limit: 50,
  })

  const wsUrl = useMemo(() => getWsUrl(), [])

  const handleIncomingAlert = useCallback((payload) => {
    setLiveAlerts((prev) => [payload, ...prev].slice(0, 100))
    const vehicle = payload?.vehicle?.vehicle_number || payload?.vehicle?.vehicle_id || 'Unknown vehicle'
    const geofence = payload?.geofence?.geofence_name || 'Unknown geofence'
    const event = payload?.event_type || 'event'
    toast.success(`${vehicle}: ${event} at ${geofence}`)
  }, [])

  const connectionStatus = useAlertStream(wsUrl, handleIncomingAlert)

  const fetchGeofences = useCallback(async () => {
    const data = await api.getGeofences(activeCategoryFilter || undefined)
    setGeofences(data)
  }, [activeCategoryFilter])

  const fetchVehicleLocations = useCallback(async (vehicleList) => {
    const locationEntries = await Promise.all(
      vehicleList.map(async (vehicle) => {
        try {
          const status = await api.getVehicleLocation(vehicle.id)
          if (!status?.current_location) {
            return null
          }

          return [vehicle.id, { ...status, vehicle_number: status.vehicle_number || vehicle.vehicle_number }]
        } catch {
          return null
        }
      }),
    )

    const nextState = {}
    locationEntries.forEach((entry) => {
      if (!entry) {
        return
      }
      nextState[entry[0]] = entry[1]
    })

    setVehicleLocationsById(nextState)
  }, [])

  const fetchVehicles = useCallback(async () => {
    const data = await api.getVehicles()
    setVehicles(data)
    await fetchVehicleLocations(data)
  }, [fetchVehicleLocations])

  const fetchAlertRules = useCallback(async () => {
    const data = await api.getAlerts()
    setAlertRules(data)
  }, [])

  const fetchViolations = useCallback(async () => {
    const params = {
      ...violationFilters,
      limit: Number(violationFilters.limit) || 50,
    }

    Object.keys(params).forEach((key) => {
      if (!params[key]) {
        delete params[key]
      }
    })

    const data = await api.getViolations(params)
    setViolations(data.violations)
    setViolationsTotal(data.totalCount)
  }, [violationFilters])

  const fetchRecentAlerts = useCallback(async () => {
    const data = await api.getRecentRealtimeAlerts(30)
    setLiveAlerts((prev) => {
      const merged = [...data, ...prev]
      const deduped = merged.filter((alert, index, arr) => {
        const alertId = alert.event_id || `${alert.vehicle?.vehicle_id}-${alert.timestamp}`
        return index === arr.findIndex((item) => (item.event_id || `${item.vehicle?.vehicle_id}-${item.timestamp}`) === alertId)
      })
      return deduped.slice(0, 100)
    })
  }, [])

  const refreshDashboard = useCallback(async () => {
    setIsRefreshing(true)
    try {
      await Promise.all([
        fetchGeofences(),
        fetchVehicles(),
        fetchAlertRules(),
        fetchViolations(),
        fetchRecentAlerts(),
      ])
    } catch (error) {
      toast.error(error?.response?.data?.error || error.message || 'Failed to load dashboard data')
    } finally {
      setIsRefreshing(false)
    }
  }, [fetchAlertRules, fetchGeofences, fetchRecentAlerts, fetchVehicles, fetchViolations])

  useEffect(() => {
    refreshDashboard()
  }, [refreshDashboard])

  const onMapPointSelected = (point) => {
    if (activeMapMode === 'geofence') {
      setGeofenceDraftPoints((prev) => [...prev, point])
      return
    }

    setLocationForm((prev) => ({
      ...prev,
      latitude: point[0].toFixed(6),
      longitude: point[1].toFixed(6),
    }))
  }

  const draftPolygon = useMemo(() => normalizePolygon(geofenceDraftPoints), [geofenceDraftPoints])

  const mapCenter = useMemo(() => {
    if (locationForm.latitude && locationForm.longitude) {
      return [Number(locationForm.latitude), Number(locationForm.longitude)]
    }

    if (geofenceDraftPoints.length > 0) {
      return geofenceDraftPoints[geofenceDraftPoints.length - 1]
    }

    const firstVehicleWithLocation = Object.values(vehicleLocationsById).find(
      (status) => status?.current_location?.latitude != null && status?.current_location?.longitude != null,
    )
    if (firstVehicleWithLocation) {
      return [
        Number(firstVehicleWithLocation.current_location.latitude),
        Number(firstVehicleWithLocation.current_location.longitude),
      ]
    }

    return defaultCenter
  }, [geofenceDraftPoints, locationForm.latitude, locationForm.longitude, vehicleLocationsById])

  const handleCreateGeofence = async (event) => {
    event.preventDefault()

    if (geofenceDraftPoints.length < 3) {
      toast.error('Choose at least 3 map points to create a polygon.')
      return
    }

    const payload = {
      ...geofenceForm,
      coordinates: normalizePolygon(geofenceDraftPoints),
    }

    try {
      await api.createGeofence(payload)
      toast.success('Geofence created.')
      setGeofenceDraftPoints([])
      setGeofenceForm({
        name: '',
        description: '',
        category: geofenceForm.category,
      })
      await fetchGeofences()
    } catch (error) {
      toast.error(error?.response?.data?.error || error.message || 'Failed to create geofence')
    }
  }

  const handleCreateVehicle = async (event) => {
    event.preventDefault()
    try {
      const created = await api.createVehicle(vehicleForm)
      toast.success(`Vehicle ${created.vehicle_number || 'created'} registered.`)
      setVehicleForm({
        vehicle_number: '',
        driver_name: '',
        vehicle_type: 'truck',
        phone: '',
      })
      await fetchVehicles()
    } catch (error) {
      toast.error(error?.response?.data?.error || error.message || 'Failed to register vehicle')
    }
  }

  const handleLocationUpdate = async (event) => {
    event.preventDefault()

    if (!locationForm.vehicle_id) {
      toast.error('Select a vehicle first.')
      return
    }

    try {
      const response = await api.updateVehicleLocation({
        vehicle_id: locationForm.vehicle_id,
        latitude: Number(locationForm.latitude),
        longitude: Number(locationForm.longitude),
        timestamp: locationForm.timestamp,
      })

      toast.success(`Location saved. Inside ${response.current_geofences?.length || 0} geofences.`)
      const status = await api.getVehicleLocation(locationForm.vehicle_id)
      setSelectedVehicleStatus(status)
      setVehicleLocationsById((prev) => ({
        ...prev,
        [locationForm.vehicle_id]: status,
      }))
      await fetchViolations()
    } catch (error) {
      toast.error(error?.response?.data?.error || error.message || 'Failed to update location')
    }
  }

  const handleConfigureAlert = async (event) => {
    event.preventDefault()

    try {
      const payload = {
        geofence_id: alertConfigForm.geofence_id,
        event_type: alertConfigForm.event_type,
      }

      if (alertConfigForm.vehicle_id) {
        payload.vehicle_id = alertConfigForm.vehicle_id
      }

      await api.configureAlert(payload)
      toast.success('Alert rule configured.')
      setAlertConfigForm((prev) => ({ ...prev, vehicle_id: '' }))
      await fetchAlertRules()
    } catch (error) {
      toast.error(error?.response?.data?.error || error.message || 'Failed to configure alert')
    }
  }

  const statusLabel = {
    connecting: 'Connecting',
    connected: 'Connected',
    reconnecting: 'Reconnecting',
    error: 'Error',
  }

  return (
    <div className="app-shell">
      <Toaster position="top-right" />

      <header className="hero-panel">
        <div>
          <p className="eyebrow">Realtime Fleet Safety</p>
          <h1>Geofencing Control Room</h1>
          <p className="hero-copy">
            Create geofences, track vehicle movement, configure alert rules, and monitor live entry or exit violations from one dashboard.
          </p>
        </div>

        <div className="hero-meta">
          <div className="status-chip">
            <span className={`status-dot ${connectionStatus}`} />
            Stream: {statusLabel[connectionStatus]}
          </div>
          <button className="btn ghost" onClick={refreshDashboard} disabled={isRefreshing}>
            {isRefreshing ? 'Refreshing...' : 'Refresh Data'}
          </button>
        </div>
      </header>

      <section className="metrics-grid">
        <article className="metric-card">
          <h3>{geofences.length}</h3>
          <p>Geofences</p>
        </article>
        <article className="metric-card">
          <h3>{vehicles.length}</h3>
          <p>Vehicles</p>
        </article>
        <article className="metric-card">
          <h3>{alertRules.length}</h3>
          <p>Alert Rules</p>
        </article>
        <article className="metric-card">
          <h3>{violationsTotal}</h3>
          <p>Violations</p>
        </article>
      </section>

      <main className="dashboard-grid">
        <section className="panel panel-map">
          <div className="panel-head">
            <h2>Map Workspace</h2>
            <div className="mode-switch">
              <button
                className={activeMapMode === 'geofence' ? 'btn small active' : 'btn small'}
                onClick={() => setActiveMapMode('geofence')}
              >
                Draw Geofence
              </button>
              <button
                className={activeMapMode === 'location' ? 'btn small active' : 'btn small'}
                onClick={() => setActiveMapMode('location')}
              >
                Pick Vehicle Location
              </button>
            </div>
          </div>

          <MapContainer center={mapCenter} zoom={5} className="map-frame">
            <TileLayer
              attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
              url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
            />
            <MapClickHandler onSelectPoint={onMapPointSelected} />

            {geofences.map((geofence) => (
              <Polygon key={geofence.id} positions={geofence.coordinates || []} pathOptions={{ color: '#f97316', weight: 2 }}>
                <Tooltip sticky>
                  {geofence.name} ({geofence.category})
                </Tooltip>
              </Polygon>
            ))}

            {draftPolygon.length > 2 && (
              <Polygon positions={draftPolygon} pathOptions={{ color: '#0ea5e9', dashArray: '8 6' }}>
                <Tooltip sticky>Draft Geofence</Tooltip>
              </Polygon>
            )}

            {geofenceDraftPoints.map((point, index) => (
              <CircleMarker
                key={`draft-${index}-${point[0]}-${point[1]}`}
                center={point}
                radius={6}
                pathOptions={{ color: '#0369a1', fillColor: '#0ea5e9', fillOpacity: 0.9 }}
              >
                <Tooltip sticky>Draft Point {index + 1}</Tooltip>
              </CircleMarker>
            ))}

            {Object.entries(vehicleLocationsById).map(([vehicleId, status]) => {
              const location = status?.current_location
              if (location?.latitude == null || location?.longitude == null) {
                return null
              }

              return (
                <CircleMarker
                  key={`vehicle-${vehicleId}`}
                  center={[Number(location.latitude), Number(location.longitude)]}
                  radius={7}
                  pathOptions={{ color: '#7c2d12', fillColor: '#f97316', fillOpacity: 0.92 }}
                >
                  <Tooltip sticky>
                    {status.vehicle_number || vehicleId}
                    <br />
                    {dayjs(location.timestamp).format('DD MMM YYYY HH:mm:ss')}
                  </Tooltip>
                </CircleMarker>
              )
            })}

            {locationForm.latitude && locationForm.longitude && (
              <CircleMarker
                center={[Number(locationForm.latitude), Number(locationForm.longitude)]}
                radius={8}
                pathOptions={{ color: '#14532d', fillColor: '#22c55e', fillOpacity: 0.95 }}
              >
                <Tooltip sticky>Selected Temporary Location</Tooltip>
              </CircleMarker>
            )}
          </MapContainer>

          <div className="draft-points">
            <span>Draft points: {geofenceDraftPoints.length}</span>
            <button className="btn tiny" onClick={() => setGeofenceDraftPoints([])}>
              Clear Draft
            </button>
          </div>
        </section>

        <section className="panel">
          <div className="panel-head">
            <h2>Create Geofence</h2>
          </div>
          <form className="form-grid" onSubmit={handleCreateGeofence}>
            <input
              placeholder="Name"
              value={geofenceForm.name}
              onChange={(event) => setGeofenceForm((prev) => ({ ...prev, name: event.target.value }))}
              required
            />
            <textarea
              placeholder="Description"
              value={geofenceForm.description}
              onChange={(event) => setGeofenceForm((prev) => ({ ...prev, description: event.target.value }))}
              rows={2}
            />
            <select
              value={geofenceForm.category}
              onChange={(event) => setGeofenceForm((prev) => ({ ...prev, category: event.target.value }))}
            >
              {categories.map((category) => (
                <option key={category} value={category}>
                  {category}
                </option>
              ))}
            </select>
            <button className="btn" type="submit">
              Save Geofence
            </button>
          </form>

          <div className="panel-head inline-space">
            <h3>Geofence List</h3>
            <select value={activeCategoryFilter} onChange={(event) => setActiveCategoryFilter(event.target.value)}>
              <option value="">All Categories</option>
              {categories.map((category) => (
                <option key={category} value={category}>
                  {category}
                </option>
              ))}
            </select>
          </div>

          <div className="list-scroll">
            {geofences.map((geofence) => (
              <article key={geofence.id} className="row-card">
                <div>
                  <strong>{geofence.name}</strong>
                  <p>{geofence.description || 'No description'}</p>
                </div>
                <span className="tag">{geofence.category}</span>
              </article>
            ))}
            {geofences.length === 0 && <p className="muted">No geofences found.</p>}
          </div>
        </section>

        <section className="panel">
          <div className="panel-head">
            <h2>Vehicle Management</h2>
          </div>
          <form className="form-grid" onSubmit={handleCreateVehicle}>
            <input
              placeholder="Vehicle Number"
              value={vehicleForm.vehicle_number}
              onChange={(event) => setVehicleForm((prev) => ({ ...prev, vehicle_number: event.target.value }))}
              required
            />
            <input
              placeholder="Driver Name"
              value={vehicleForm.driver_name}
              onChange={(event) => setVehicleForm((prev) => ({ ...prev, driver_name: event.target.value }))}
              required
            />
            <select
              value={vehicleForm.vehicle_type}
              onChange={(event) => setVehicleForm((prev) => ({ ...prev, vehicle_type: event.target.value }))}
              required
            >
              {vehicleTypes.map((vehicleType) => (
                <option key={vehicleType} value={vehicleType}>
                  {vehicleType}
                </option>
              ))}
            </select>
            <input
              placeholder="Phone"
              value={vehicleForm.phone}
              onChange={(event) => setVehicleForm((prev) => ({ ...prev, phone: event.target.value }))}
              required
            />
            <button className="btn" type="submit">
              Register Vehicle
            </button>
          </form>

          <div className="list-scroll">
            {vehicles.map((vehicle) => (
              <article key={vehicle.id} className="row-card">
                <div>
                  <strong>{vehicle.vehicle_number}</strong>
                  <p>
                    {vehicle.driver_name} | {vehicle.vehicle_type}
                  </p>
                </div>
                <span className="tag">{vehicle.status || 'active'}</span>
              </article>
            ))}
            {vehicles.length === 0 && <p className="muted">No vehicles registered.</p>}
          </div>
        </section>

        <section className="panel">
          <div className="panel-head">
            <h2>Location Updates</h2>
          </div>
          <form className="form-grid" onSubmit={handleLocationUpdate}>
            <select
              value={locationForm.vehicle_id}
              onChange={(event) => setLocationForm((prev) => ({ ...prev, vehicle_id: event.target.value }))}
              required
            >
              <option value="">Select Vehicle</option>
              {vehicles.map((vehicle) => (
                <option key={vehicle.id} value={vehicle.id}>
                  {vehicle.vehicle_number}
                </option>
              ))}
            </select>
            <input
              type="number"
              step="any"
              placeholder="Latitude"
              value={locationForm.latitude}
              onChange={(event) => setLocationForm((prev) => ({ ...prev, latitude: event.target.value }))}
              required
            />
            <input
              type="number"
              step="any"
              placeholder="Longitude"
              value={locationForm.longitude}
              onChange={(event) => setLocationForm((prev) => ({ ...prev, longitude: event.target.value }))}
              required
            />
            <input
              type="datetime-local"
              value={locationForm.timestamp}
              onChange={(event) => setLocationForm((prev) => ({ ...prev, timestamp: event.target.value }))}
              required
            />
            <button className="btn" type="submit">
              Update Location
            </button>
          </form>

          <div className="status-block">
            <h3>Current Vehicle Status</h3>
            {!selectedVehicleStatus && <p className="muted">Update a location to fetch current geofence status.</p>}
            {selectedVehicleStatus && (
              <>
                <p>
                  <strong>{selectedVehicleStatus.vehicle_number}</strong>
                </p>
                <p>
                  {selectedVehicleStatus.current_location?.latitude}, {selectedVehicleStatus.current_location?.longitude}
                </p>
                <div className="pill-wrap">
                  {(selectedVehicleStatus.current_geofences || []).map((zone) => (
                    <span key={zone.geofence_id} className="tag">
                      {zone.geofence_name}
                    </span>
                  ))}
                  {(selectedVehicleStatus.current_geofences || []).length === 0 && <span className="muted">Outside all geofences</span>}
                </div>
              </>
            )}
          </div>
        </section>

        <section className="panel">
          <div className="panel-head">
            <h2>Alert Configuration</h2>
          </div>
          <form className="form-grid" onSubmit={handleConfigureAlert}>
            <select
              value={alertConfigForm.geofence_id}
              onChange={(event) => setAlertConfigForm((prev) => ({ ...prev, geofence_id: event.target.value }))}
              required
            >
              <option value="">Select Geofence</option>
              {geofences.map((geofence) => (
                <option key={geofence.id} value={geofence.id}>
                  {geofence.name}
                </option>
              ))}
            </select>

            <select
              value={alertConfigForm.vehicle_id}
              onChange={(event) => setAlertConfigForm((prev) => ({ ...prev, vehicle_id: event.target.value }))}
            >
              <option value="">All Vehicles</option>
              {vehicles.map((vehicle) => (
                <option key={vehicle.id} value={vehicle.id}>
                  {vehicle.vehicle_number}
                </option>
              ))}
            </select>

            <select
              value={alertConfigForm.event_type}
              onChange={(event) => setAlertConfigForm((prev) => ({ ...prev, event_type: event.target.value }))}
            >
              {eventTypes.map((eventType) => (
                <option key={eventType} value={eventType}>
                  {eventType}
                </option>
              ))}
            </select>
            <button className="btn" type="submit">
              Configure Alert
            </button>
          </form>

          <div className="list-scroll">
            {alertRules.map((rule) => (
              <article key={rule.alert_id || `${rule.geofence_id}-${rule.vehicle_id}-${rule.event_type}`} className="row-card">
                <div>
                  <strong>{rule.geofence_name || rule.geofence_id}</strong>
                  <p>
                    {rule.vehicle_number || 'All vehicles'} | {rule.event_type}
                  </p>
                </div>
                <span className="tag">{rule.status || 'active'}</span>
              </article>
            ))}
            {alertRules.length === 0 && <p className="muted">No alert rules configured.</p>}
          </div>
        </section>

        <section className="panel">
          <div className="panel-head">
            <h2>Violation History</h2>
          </div>
          <form
            className="form-grid compact"
            onSubmit={(event) => {
              event.preventDefault()
              fetchViolations().catch((error) => {
                toast.error(error?.response?.data?.error || error.message || 'Failed to fetch violations')
              })
            }}
          >
            <select
              value={violationFilters.vehicle_id}
              onChange={(event) => setViolationFilters((prev) => ({ ...prev, vehicle_id: event.target.value }))}
            >
              <option value="">All Vehicles</option>
              {vehicles.map((vehicle) => (
                <option key={vehicle.id} value={vehicle.id}>
                  {vehicle.vehicle_number}
                </option>
              ))}
            </select>
            <select
              value={violationFilters.geofence_id}
              onChange={(event) => setViolationFilters((prev) => ({ ...prev, geofence_id: event.target.value }))}
            >
              <option value="">All Geofences</option>
              {geofences.map((geofence) => (
                <option key={geofence.id} value={geofence.id}>
                  {geofence.name}
                </option>
              ))}
            </select>
            <input
              type="datetime-local"
              value={violationFilters.start_date}
              onChange={(event) => setViolationFilters((prev) => ({ ...prev, start_date: event.target.value }))}
            />
            <input
              type="datetime-local"
              value={violationFilters.end_date}
              onChange={(event) => setViolationFilters((prev) => ({ ...prev, end_date: event.target.value }))}
            />
            <input
              type="number"
              min={1}
              max={500}
              value={violationFilters.limit}
              onChange={(event) => setViolationFilters((prev) => ({ ...prev, limit: event.target.value }))}
            />
            <button className="btn" type="submit">
              Apply Filters
            </button>
          </form>

          <div className="list-scroll tall">
            {violations.map((item) => (
              <article key={item.id || `${item.vehicle_id}-${item.timestamp}`} className="row-card">
                <div>
                  <strong>
                    {item.vehicle_number} {item.event_type}
                  </strong>
                  <p>{item.geofence_name}</p>
                </div>
                <span className="tag">{dayjs(item.timestamp).format('DD MMM HH:mm')}</span>
              </article>
            ))}
            {violations.length === 0 && <p className="muted">No violations found.</p>}
          </div>
        </section>

        <section className="panel panel-alerts">
          <div className="panel-head">
            <h2>Live Alerts Feed</h2>
          </div>
          <div className="list-scroll tall">
            {liveAlerts.map((alert, index) => (
              <article key={alert.event_id || `${alert.timestamp}-${index}`} className="row-card critical">
                <div>
                  <strong>
                    {(alert.vehicle?.vehicle_number || alert.vehicle?.vehicle_id || 'Vehicle')} {alert.event_type}
                  </strong>
                  <p>
                    {alert.geofence?.geofence_name || 'Unknown geofence'} ({alert.geofence?.category || 'unknown'})
                  </p>
                  <p>
                    {alert.location?.latitude}, {alert.location?.longitude}
                  </p>
                </div>
                <span className="tag">{dayjs(alert.timestamp).format('DD MMM HH:mm:ss')}</span>
              </article>
            ))}
            {liveAlerts.length === 0 && <p className="muted">No live alerts yet.</p>}
          </div>
        </section>
      </main>
    </div>
  )
}

export default App
