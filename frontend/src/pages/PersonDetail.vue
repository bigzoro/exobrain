<template>
  <div class="page" v-if="state">
    <div class="hdr">
      <h2 style="margin:0;">{{ state.name }}</h2>
      <div class="stats">
        <div class="pill">笔记 {{ state.stats?.notes || 0 }}</div>
        <div class="pill">提醒 {{ state.stats?.reminders || 0 }}</div>
        <div class="pill">承诺待办 {{ state.stats?.promises_pending || 0 }}</div>
      </div>
    </div>

    <div class="grid">
      <section class="block">
        <h3>联系方式</h3>
        <div class="list">
          <div v-for="c in state.contacts" :key="c.id" class="row-item">
            <b>{{ c.kind }}</b>：<span>{{ c.value }}</span>
            <em v-if="c.note" class="muted">（{{ c.note }}）</em>
          </div>
          <div class="row-item muted" v-if="!state.contacts?.length">暂无</div>
        </div>
        <div class="row add">
          <select v-model="newContact.kind">
            <option value="phone">phone</option>
            <option value="email">email</option>
            <option value="wechat">wechat</option>
            <option value="other">other</option>
          </select>
          <input v-model="newContact.value" placeholder="号码/邮箱/ID"/>
          <input v-model="newContact.note" placeholder="备注"/>
          <button class="btn" @click="addContact">添加</button>
        </div>
      </section>

      <section class="block">
        <h3>生日</h3>
        <div v-if="state.birthday">
          <div>{{ state.birthday.year ? (state.birthday.year + '年') : '' }}{{ state.birthday.month }}月{{ state.birthday.day }}日</div>
          <div class="muted">下次：{{ formatDate(state.birthday.next_at) }}（剩余 {{ state.birthday.days_left }} 天）</div>
        </div>
        <div v-else class="muted">暂无记录</div>
      </section>

      <section class="block">
        <h3>承诺 / 跟进</h3>
        <div class="list">
          <div v-for="p in state.open_promises" :key="p.id" class="row-item">
            <span>{{ p.text }}</span>
            <span class="muted" v-if="p.due_at"> · 截止：{{ formatDate(p.due_at) }}</span>
            <button class="mini" @click="markDone(p)">标记完成</button>
          </div>
          <div class="row-item muted" v-if="!state.open_promises?.length">暂无待办</div>
        </div>
        <div class="row add">
          <input v-model="newPr.text" placeholder="例如：周五之前把报价发给我"/>
          <input v-model="newPr.due" placeholder="截止日期（YYYY-MM-DD，可空）"/>
          <button class="btn" @click="addPromise">添加</button>
        </div>
      </section>

      <section class="block wide">
        <h3>相关笔记（最近）</h3>
        <div class="list">
          <div v-for="n in state.recent_notes" :key="n.id" class="row-item">
            <b>{{ n.title || ('#'+n.id) }}</b>
            <span class="muted"> · {{ formatDate(n.created_at) }}</span>
          </div>
          <div class="row-item muted" v-if="!state.recent_notes?.length">暂无</div>
        </div>
      </section>

      <section class="block wide">
        <h3>即将到来的提醒</h3>
        <div class="list">
          <div v-for="r in state.upcoming_reminders" :key="r.id" class="row-item">
            <span>{{ r.text }}</span>
            <span class="muted"> · {{ formatDate(r.when_at) }}</span>
          </div>
          <div class="row-item muted" v-if="!state.upcoming_reminders?.length">暂无</div>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import api from '../api/api'

const route = useRoute()
const id = parseInt(route.params.id)

const state = ref(null)
const newContact = ref({ kind: 'phone', value: '', note: '' })
const newPr = ref({ text: '', due: '' })

function formatDate(d){
  if(!d) return ''
  const dt = new Date(d)
  const y=dt.getFullYear(), m=String(dt.getMonth()+1).padStart(2,'0'), dd=String(dt.getDate()).padStart(2,'0')
  return `${y}-${m}-${dd}`
}

async function load(){
  state.value = await api.getPerson(id)
}

async function addContact(){
  if(!newContact.value.value) return
  await api.addContact(id, newContact.value)
  newContact.value = { kind: 'phone', value: '', note: '' }
  await load()
}

async function addPromise(){
  if(!newPr.value.text) return
  let dueAt = undefined
  if(newPr.value.due){
    dueAt = new Date(newPr.value.due + 'T00:00:00Z').toISOString()
  }
  await api.createPromise({ person_id: id, text: newPr.value.text, due_at: dueAt })
  newPr.value = { text: '', due: '' }
  await load()
}

async function markDone(p){
  await api.updatePromise(p.id, { status: 'done' })
  await load()
}

onMounted(load)
</script>

<style scoped>
.page{ padding:16px; }
.hdr{ display:flex; align-items:center; justify-content:space-between; }
.stats{ display:flex; gap:8px; }
.pill{ background:#f5f7fb; border-radius:999px; padding:6px 10px; font-size:12px; color:#335; }
.grid{ display:grid; grid-template-columns: 1fr 1fr; gap:16px; margin-top:14px; }
.block{ padding:14px; border:1px solid #eee; border-radius:12px; background:#fff; }
.block.wide{ grid-column: 1 / span 2; }
.list{ display:flex; flex-direction:column; gap:8px; }
.row{ display:flex; gap:8px; align-items:center; }
.row.add input, .row.add select{ padding:6px 8px; border:1px solid #ddd; border-radius:8px; }
.btn{ padding:6px 12px; border:0; background:#2b7cff; color:#fff; border-radius:8px; cursor:pointer; }
.mini{ margin-left:auto; padding:4px 8px; border:0; background:#0bb07b; color:#fff; border-radius:6px; cursor:pointer; }
.row-item{ padding:8px 10px; border:1px solid #f0f0f0; border-radius:8px; }
.muted{ color:#888; }
</style>
