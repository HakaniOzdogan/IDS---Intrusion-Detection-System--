import DashboardView from '../views/DashboardView.vue'
import EventsView from '../views/EventsView.vue'
import AlertsView from '../views/AlertsView.vue'
import RulesView from '../views/RulesView.vue'
import SettingsView from '../views/SettingsView.vue'

export default [
  { path: '/', name: 'dashboard', component: DashboardView },
  { path: '/events', name: 'events', component: EventsView },
  { path: '/alerts', name: 'alerts', component: AlertsView },
  { path: '/rules', name: 'rules', component: RulesView },
  { path: '/settings', name: 'settings', component: SettingsView },
]
