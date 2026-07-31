<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../api/client'
import SeverityBadge from '../components/SeverityBadge.vue'

const rules = ref([])
const error = ref(null)

onMounted(async () => {
  try {
    rules.value = await api.getRules()
  } catch (err) {
    error.value = err.message
  }
})
</script>

<template>
  <h1>Rules</h1>
  <p class="hint">Salt okunur görünüm — kural ekleme/düzenleme ileride eklenecek.</p>
  <p v-if="error" class="card">API'ye ulaşılamadı: {{ error }}</p>

  <div class="card">
    <table>
      <thead>
        <tr>
          <th>ID</th>
          <th>İsim</th>
          <th>Protokol</th>
          <th>Severity</th>
          <th>Durum</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="r in rules" :key="r.id">
          <td>{{ r.id }}</td>
          <td>{{ r.name }}</td>
          <td>{{ r.protocol }}</td>
          <td><SeverityBadge :severity="r.severity" /></td>
          <td>{{ r.enabled ? 'Aktif' : 'Pasif' }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.hint {
  color: var(--text-muted);
  margin-bottom: 16px;
}
</style>
