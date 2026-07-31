<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { api } from '../api/client'
import SeverityBadge from '../components/SeverityBadge.vue'

const events = ref([])
const error = ref(null)
const filterSource = ref('all')
const filterIP = ref('')

let stopStream = null

onMounted(async () => {
  try {
    events.value = (await api.getEvents()).reverse()
  } catch (err) {
    error.value = err.message
  }
  stopStream = api.streamEvents((e) => {
    events.value.unshift(e)
    if (events.value.length > 200) events.value.pop()
  })
})

onUnmounted(() => {
  stopStream?.()
})

const filtered = computed(() =>
  events.value.filter((e) => {
    if (filterSource.value !== 'all' && e.source !== filterSource.value) return false
    if (filterIP.value && !e.source_ip?.includes(filterIP.value) && !e.dest_ip?.includes(filterIP.value)) {
      return false
    }
    return true
  }),
)
</script>

<template>
  <h1>Live Event Feed</h1>
  <p v-if="error" class="card">API'ye ulaşılamadı: {{ error }}</p>

  <div class="filters">
    <select v-model="filterSource">
      <option value="all">Tüm kaynaklar</option>
      <option value="nids">NIDS</option>
      <option value="hids">HIDS</option>
    </select>
    <input v-model="filterIP" placeholder="IP filtrele..." />
  </div>

  <div class="card">
    <table>
      <thead>
        <tr>
          <th>Zaman</th>
          <th>Kaynak</th>
          <th>Tip</th>
          <th>Severity</th>
          <th>Source IP</th>
          <th>Dest IP</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="e in filtered" :key="e.id">
          <td>{{ new Date(e.timestamp).toLocaleTimeString() }}</td>
          <td>{{ e.source }}</td>
          <td>{{ e.type }}</td>
          <td><SeverityBadge :severity="e.severity" /></td>
          <td>{{ e.source_ip }}</td>
          <td>{{ e.dest_ip }}</td>
        </tr>
        <tr v-if="!filtered.length">
          <td colspan="6">Eşleşen event yok.</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.filters {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
}
</style>
