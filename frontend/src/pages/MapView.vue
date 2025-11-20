<template>
  <div class="map-view">
    <div class="page-header">
      <h2>地图服务</h2>
      <p class="muted">地理编码、地点搜索、路线规划等功能</p>
    </div>

    <div class="tabs">
      <button 
        v-for="tab in tabs" 
        :key="tab.id"
        :class="['tab-button', { active: activeTab === tab.id }]"
        @click="activeTab = tab.id"
      >
        {{ tab.label }}
      </button>
    </div>

    <div class="tab-content">
      <!-- 地理编码 -->
      <div v-if="activeTab === 'geocode'" class="tab-panel">
        <GeocodePanel />
      </div>

      <!-- 地点搜索 -->
      <div v-if="activeTab === 'search'" class="tab-panel">
        <PlaceSearchPanel />
      </div>

      <!-- 路线规划 -->
      <div v-if="activeTab === 'route'" class="tab-panel">
        <RoutePlanningPanel />
      </div>

      <!-- 周边搜索 -->
      <div v-if="activeTab === 'nearby'" class="tab-panel">
        <NearbySearchPanel />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import GeocodePanel from '../components/map/GeocodePanel.vue'
import PlaceSearchPanel from '../components/map/PlaceSearchPanel.vue'
import RoutePlanningPanel from '../components/map/RoutePlanningPanel.vue'
import NearbySearchPanel from '../components/map/NearbySearchPanel.vue'

const activeTab = ref('geocode')

const tabs = [
  { id: 'geocode', label: '地理编码' },
  { id: 'search', label: '地点搜索' },
  { id: 'route', label: '路线规划' },
  { id: 'nearby', label: '周边搜索' },
]
</script>

<style scoped>
.map-view {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  margin-bottom: 24px;
}

.page-header h2 {
  margin: 0 0 8px 0;
  font-size: 24px;
  color: var(--text, #e8edf7);
}

.page-header .muted {
  color: var(--muted, #9aa4b2);
  font-size: 14px;
  margin: 0;
}

.tabs {
  display: flex;
  gap: 8px;
  margin-bottom: 24px;
  border-bottom: 2px solid var(--border, #1a2130);
}

.tab-button {
  padding: 12px 24px;
  background: transparent;
  border: none;
  border-bottom: 2px solid transparent;
  color: var(--muted, #9aa4b2);
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
  margin-bottom: -2px;
}

.tab-button:hover {
  color: var(--text, #e8edf7);
}

.tab-button.active {
  color: var(--primary, #6aa1ff);
  border-bottom-color: var(--primary, #6aa1ff);
}

.tab-content {
  min-height: 400px;
}

.tab-panel {
  animation: fadeIn 0.3s ease-in;
}

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
</style>

