<template>
  <div class="card">
    <h3>知识图谱（人–事–文档）</h3>
    <div class="row mt-2" style="gap:8px; align-items: center;">
      <select v-model="seed.type" class="select" style="width:140px;">
        <option value="person">人物</option>
        <option value="note">笔记</option>
        <option value="reminder">提醒</option>
      </select>
      <input v-model="seedName" class="input" placeholder="输入人物姓名（或直接填ID在右侧）" style="max-width:280px;" />
      <button class="btn btn-ghost" @click="resolvePerson" :disabled="seed.type!=='person'">按姓名查ID</button>
      <input v-model.number="seed.id" class="input" placeholder="节点ID" style="width:140px;" />
      <select v-model.number="depth" class="select" style="width:120px;">
        <option :value="1">1 跳</option>
        <option :value="2">2 跳</option>
        <option :value="3">3 跳</option>
      </select>
      <button class="btn" @click="loadGraph">加载</button>
    </div>
  </div>

  <div class="card mt-3">
    <div class="graph-controls">
      <div class="graph-info">
        <span class="info-item">节点：<strong>{{ nodes.length }}</strong></span>
        <span class="info-item">边：<strong>{{ edges.length }}</strong></span>
      </div>
      <div class="graph-actions">
        <button class="btn-small" @click="resetView" title="重置视图">重置</button>
        <button class="btn-small" @click="zoomIn" title="放大">+</button>
        <button class="btn-small" @click="zoomOut" title="缩小">-</button>
        <button class="btn-small" @click="toggleLabels" title="切换标签显示">
          {{ showLabels ? '隐藏标签' : '显示标签' }}
        </button>
      </div>
    </div>
    <div class="graph-hint muted">
      💡 拖拽节点移动位置；点击节点高亮相邻关系；双击节点查看详情
    </div>
    <div ref="holder" class="graph-container"></div>
    <div v-if="selectedNode" class="node-info">
      <h4>节点信息</h4>
      <div class="info-content">
        <p><strong>类型：</strong>{{ selectedNode.type }}</p>
        <p><strong>ID：</strong>{{ selectedNode.raw_id }}</p>
        <p v-if="selectedNode.label"><strong>标签：</strong>{{ selectedNode.label }}</p>
        <button class="btn-small" @click="selectedNode = null">关闭</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../api/api'

const seed = ref({ type: 'person', id: 0 })
const seedName = ref('')
const depth = ref(2)
const nodes = ref([])
const edges = ref([])
const showLabels = ref(true)
const selectedNode = ref(null)

const holder = ref(null)
let svg, gLinks, gNodes, gLabels, sim, zoom
let state = {}
let currentZoom = 1

async function resolvePerson(){
  if(!seedName.value.trim()) return alert('请输入姓名')
  try {
    const row = await api.graphFindPerson(seedName.value.trim())
    seed.value = { type: 'person', id: row.id }
  } catch(e){ alert('未找到该人物：' + (e.message || e)) }
}

async function loadGraph(){
  if(!seed.value.id) return alert('请先填写 ID（或用姓名查询）')
  const res = await api.graphEgo(seed.value.type, seed.value.id, depth.value, 800)
  nodes.value = res.nodes || []
  edges.value = res.edges || []
  draw()
}

function init(){
  const el = holder.value
  el.innerHTML = ''
  svg = d3.select(el).append('svg').attr('width', el.clientWidth).attr('height', el.clientHeight)
  
  // 添加缩放和平移支持
  zoom = d3.zoom()
    .scaleExtent([0.1, 4])
    .on('zoom', (event) => {
      gLinks.attr('transform', event.transform)
      gNodes.attr('transform', event.transform)
      gLabels.attr('transform', event.transform)
      currentZoom = event.transform.k
    })
  
  svg.call(zoom)
  
  const container = svg.append('g')
  gLinks = container.append('g').attr('class', 'links')
  gNodes = container.append('g').attr('class', 'nodes')
  gLabels = container.append('g').attr('class', 'labels')
  
  state = { width: el.clientWidth, height: el.clientHeight }
  
  window.addEventListener('resize', () => {
    const w = el.clientWidth, h = el.clientHeight
    svg.attr('width', w).attr('height', h)
    state.width = w; state.height = h
    if (sim) {
      sim.force('center', d3.forceCenter(w/2, h/2))
      sim.alpha(0.3).restart()
    }
  })
}

function draw(){
  if(sim) sim.stop()
  
  // 清除选择
  selectedNode.value = null
  
  sim = d3.forceSimulation(nodes.value)
      .force('link', d3.forceLink(edges.value).id(d => d.id).distance(120).strength(0.6))
      .force('charge', d3.forceManyBody().strength(-300))
      .force('center', d3.forceCenter(state.width/2, state.height/2))
      .force('collision', d3.forceCollide().radius(d => d.type === 'person' ? 20 : 15))

  const link = gLinks.selectAll('line').data(edges.value, d => d.from + '->' + d.to)
  link.exit().remove()
  const linkEnter = link.enter().append('line')
      .attr('stroke', '#4a5568')
      .attr('stroke-width', d => Math.max(1, Math.min(4, (d.w || 1) * 1.5)))
      .attr('stroke-opacity', 0.6)
  const linkAll = linkEnter.merge(link)

  const color = (t) => t==='person' ? '#6aa1ff' : (t==='note' ? '#47d18c' : '#ffc857')
  const node = gNodes.selectAll('circle').data(nodes.value, d => d.id)
  node.exit().remove()
  const nodeEnter = node.enter().append('circle')
      .attr('r', d => d.type==='person' ? 12 : 9)
      .attr('fill', d => color(d.type))
      .attr('stroke', '#fff').attr('stroke-width', 2)
      .style('cursor', 'pointer')
      .call(drag(sim))
      .on('click', (evt, d) => {
        evt.stopPropagation()
        highlight(d.id)
        selectedNode.value = d
      })
      .on('dblclick', (evt, d) => {
        evt.stopPropagation()
        // 双击查看详情
        if (d.type === 'person') {
          window.location.href = `/people/${d.raw_id}`
        } else if (d.type === 'note') {
          window.location.href = `/notes/${d.raw_id}`
        }
      })
  const nodeAll = nodeEnter.merge(node)
  
  // 添加鼠标悬停效果
  nodeAll
    .on('mouseenter', function(evt, d) {
      d3.select(this).attr('r', d => d.type==='person' ? 15 : 12)
    })
    .on('mouseleave', function(evt, d) {
      d3.select(this).attr('r', d => d.type==='person' ? 12 : 9)
    })

  const label = gLabels.selectAll('text').data(nodes.value, d => d.id)
  label.exit().remove()
  const labelEnter = label.enter().append('text')
      .text(d => (d.label || (d.type + ':' + d.raw_id)))
      .attr('font-size', 12)
      .attr('fill', '#d6def0')
      .attr('stroke', '#0b0d12').attr('stroke-width', 3)
      .attr('paint-order', 'stroke')
      .style('pointer-events', 'none')
      .style('opacity', showLabels.value ? 1 : 0)
  const labelAll = labelEnter.merge(label)
  labelAll.style('opacity', showLabels.value ? 1 : 0)

  sim.on('tick', () => {
    linkAll.attr('x1', d => d.source.x).attr('y1', d => d.source.y)
        .attr('x2', d => d.target.x).attr('y2', d => d.target.y)
    nodeAll.attr('cx', d => d.x).attr('cy', d => d.y)
    labelAll.attr('x', d => d.x + 12).attr('y', d => d.y + 4)
  })
}

function drag(simulation){
  function dragstarted(event,d){ if(!event.active) simulation.alphaTarget(0.3).restart(); d.fx=d.x; d.fy=d.y }
  function dragged(event,d){ d.fx=event.x; d.fy=event.y }
  function dragended(event,d){ if(!event.active) simulation.alphaTarget(0); d.fx=null; d.fy=null }
  return d3.drag().on('start', dragstarted).on('drag', dragged).on('end', dragended)
}

function highlight(id) {
  if (!id) {
    // 清除所有高亮
    gNodes.selectAll('circle').attr('opacity', 1).attr('stroke-width', 2)
    gLabels.selectAll('text').attr('opacity', showLabels.value ? 1 : 0)
    gLinks.selectAll('line').attr('opacity', 0.6).attr('stroke-width', d => Math.max(1, Math.min(4, (d.w || 1) * 1.5)))
    return
  }
  
  const adj = new Set([id])
  edges.value.forEach(e => {
    if (e.from === id) adj.add(e.to)
    if (e.to === id) adj.add(e.from)
  })
  
  gNodes.selectAll('circle')
    .attr('opacity', d => adj.has(d.id) ? 1 : 0.2)
    .attr('stroke-width', d => adj.has(d.id) ? 3 : 2)
  
  gLabels.selectAll('text')
    .attr('opacity', d => {
      if (!showLabels.value) return 0
      return adj.has(d.id) ? 1 : 0.2
    })
  
  gLinks.selectAll('line')
    .attr('opacity', d => {
      if (d.source.id === id || d.target.id === id) return 1
      if (adj.has(d.source.id) && adj.has(d.target.id)) return 0.8
      return 0.1
    })
    .attr('stroke-width', d => {
      if (d.source.id === id || d.target.id === id) return Math.max(3, (d.w || 1) * 2.5)
      return Math.max(1, Math.min(4, (d.w || 1) * 1.5))
    })
}

function resetView() {
  if (svg && zoom) {
    svg.transition().duration(750).call(
      zoom.transform,
      d3.zoomIdentity.translate(state.width/2, state.height/2).scale(1)
    )
  }
  selectedNode.value = null
  highlight(null) // 清除高亮
}

function zoomIn() {
  if (svg && zoom) {
    svg.transition().duration(200).call(zoom.scaleBy, 1.2)
  }
}

function zoomOut() {
  if (svg && zoom) {
    svg.transition().duration(200).call(zoom.scaleBy, 0.8)
  }
}

function toggleLabels() {
  showLabels.value = !showLabels.value
  if (gLabels) {
    gLabels.selectAll('text').style('opacity', showLabels.value ? 1 : 0)
  }
}

onMounted(async () => {
  const mod = await import('https://cdn.skypack.dev/d3@7')
  window.d3 = mod
  init()
  // 点击空白区域清除选择
  if (holder.value) {
    holder.value.addEventListener('click', (e) => {
      if (e.target === holder.value || e.target.tagName === 'svg') {
        selectedNode.value = null
        highlight(null)
      }
    })
  }
  
  // 页面加载时自动加载第一个联系人的图谱
  try {
    // 获取所有联系人（限制1个，获取最新的）
    const people = await api.peopleSearch('?limit=1')
    if (people && people.length > 0) {
      // 自动加载第一个联系人的图谱
      seed.value = { type: 'person', id: people[0].id }
      await loadGraph()
    }
  } catch (e) {
    // 如果获取联系人失败，静默失败，用户可以手动输入
    console.log('自动加载图谱失败，可以手动输入ID或姓名:', e)
  }
})
</script>

<style scoped>
.graph-controls {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.graph-info {
  display: flex;
  gap: 16px;
}

.info-item {
  font-size: 14px;
  color: var(--muted, #888);
}

.info-item strong {
  color: var(--text, #333);
  font-weight: 600;
}

.graph-actions {
  display: flex;
  gap: 8px;
}

.btn-small {
  padding: 4px 12px;
  font-size: 12px;
  border: 1px solid var(--border, #ddd);
  background: var(--bg, #fff);
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-small:hover {
  background: var(--hover-bg, #f5f5f5);
  border-color: var(--primary, #6aa1ff);
}

.graph-hint {
  font-size: 12px;
  margin-bottom: 12px;
  padding: 8px;
  background: var(--hint-bg, #f0f4ff);
  border-radius: 6px;
}

.graph-container {
  width: 100%;
  height: 600px;
  border: 1px solid var(--border, #ddd);
  border-radius: 12px;
  background: #0c111b;
  position: relative;
  overflow: hidden;
}

.node-info {
  position: absolute;
  top: 20px;
  right: 20px;
  background: rgba(12, 17, 27, 0.95);
  border: 1px solid #4a5568;
  border-radius: 8px;
  padding: 16px;
  min-width: 200px;
  z-index: 10;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
}

.node-info h4 {
  margin: 0 0 12px 0;
  color: #d6def0;
  font-size: 16px;
}

.info-content p {
  margin: 8px 0;
  color: #d6def0;
  font-size: 14px;
}

.info-content strong {
  color: #6aa1ff;
}
</style>
