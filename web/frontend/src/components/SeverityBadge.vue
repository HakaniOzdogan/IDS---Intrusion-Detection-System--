<script setup>
defineProps({ severity: { type: String, required: true } })
</script>

<template>
  <span class="severity" :class="severity">{{ severity }}</span>
</template>
