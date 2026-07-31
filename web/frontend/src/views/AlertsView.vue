<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../api/client'
import SeverityBadge from '../components/SeverityBadge.vue'

const alerts = ref([])
const error = ref(null)
const selected = ref(null)

onMounted(async () => {
  try {
    alerts.value = (await api.getAlerts()).sort((a, b) => b.score - a.score)
  } catch (err) {
    error.value = err.message
  }
})
</script>

<template>
  <h1>Alerts</h1>
  <p v-if="error" class="card">API'ye ulaşılamadı: {{ error }}</p>

  <div class="layout">
    <div class="card list">
      <table>
        <thead>
          <tr>
            <th>Zaman</th>
            <th>Başlık</th>
            <th>Severity</th>
            <th>Skor</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="a in alerts"
            :key="a.id"
            class="row"
            :class="{ active: selected?.id === a.id }"
            @click="selected = a"
          >
            <td>{{ new Date(a.timestamp).toLocaleString() }}</td>
            <td>{{ a.title }}</td>
            <td><SeverityBadge :severity="a.severity" /></td>
            <td>{{ a.score.toFixed(1) }}</td>
          </tr>
          <tr v-if="!alerts.length">
            <td colspan="4">Henüz alarm yok.</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="card detail" v-if="selected">
      <h3>{{ selected.title }}</h3>
      <SeverityBadge :severity="selected.severity" />
      <p>{{ selected.description }}</p>
      <dl>
        <dt>Skor</dt>
        <dd>{{ selected.score.toFixed(1) }}</dd>
        <dt>Kural</dt>
        <dd>{{ selected.rule_id || '-' }}</dd>
        <dt>İlgili Event'ler</dt>
        <dd>{{ selected.event_ids.join(', ') }}</dd>
      </dl>
    </div>
    <div class="card detail" v-else>
      <p>Detay görmek için bir alarm seçin.</p>
    </div>
  </div>
</template>

<style scoped>
.layout {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 16px;
  align-items: start;
}

.row {
  cursor: pointer;
}
.row:hover {
  background: var(--border);
}
.row.active {
  background: var(--accent-bg, var(--border));
}

dl {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 4px 12px;
  margin: 12px 0 0;
}
dt {
  color: var(--text-muted);
}

@media (max-width: 900px) {
  .layout {
    grid-template-columns: 1fr;
  }
}
</style>
