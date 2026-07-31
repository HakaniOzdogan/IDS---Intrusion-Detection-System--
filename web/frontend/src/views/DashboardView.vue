<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../api/client'

const status = ref(null)
const error = ref(null)

onMounted(async () => {
  try {
    status.value = await api.getStatus()
  } catch (err) {
    error.value = err.message
  }
})

const severityOrder = ['critical', 'high', 'medium', 'low']
</script>

<template>
  <h1>Dashboard</h1>
  <p v-if="error" class="card">API'ye ulaşılamadı: {{ error }}</p>

  <div v-else-if="status" class="grid">
    <div class="card stat">
      <div class="stat-label">Aktif Sensörler</div>
      <div class="stat-value">{{ status.active_sensors }}</div>
    </div>
    <div class="card stat">
      <div class="stat-label">Son 24 Saatte Alarm</div>
      <div class="stat-value">{{ status.alerts_last_24h }}</div>
    </div>
    <div class="card stat">
      <div class="stat-label">Çalışma Süresi</div>
      <div class="stat-value">{{ status.uptime_seconds }}s</div>
    </div>
    <div class="card">
      <div class="stat-label">Severity Dağılımı</div>
      <ul class="breakdown">
        <li v-for="sev in severityOrder" :key="sev">
          <span class="severity" :class="sev">{{ sev }}</span>
          <span>{{ status.severity_breakdown[sev] || 0 }}</span>
        </li>
      </ul>
    </div>
  </div>

  <p v-else class="card">Yükleniyor...</p>
</template>

<style scoped>
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 16px;
}

.stat-label {
  color: var(--text-muted);
  font-size: 13px;
  margin-bottom: 8px;
}

.stat-value {
  font-size: 32px;
  font-weight: 700;
}

.breakdown {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.breakdown li {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
