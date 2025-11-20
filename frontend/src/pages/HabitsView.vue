<template>
  <div class="habits-view">
    <h2>使用习惯分析</h2>
    <UserHabits />
  </div>
</template>

<script setup>
import UserHabits from '../components/UserHabits.vue'
</script>

<style scoped>
.habits-view {
  padding: 16px;
}

.habits-view h2 {
  margin-bottom: 16px;
}
</style>

