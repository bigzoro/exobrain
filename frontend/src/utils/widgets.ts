/**
 * 桌面小组件工具
 * 提供小组件数据接口和配置
 * 注意：小组件的原生实现需要在iOS和Android原生代码中完成
 */
import { api } from '../api/api'

// 小组件类型
export const WidgetType = {
  TODAY_TASKS: 'today_tasks',
  QUICK_NOTE: 'quick_note',
  KNOWLEDGE_CARD: 'knowledge_card',
  CONTACTS: 'contacts',
  STATS: 'stats'
} as const

// 小组件数据接口
export interface WidgetData {
  type: string
  title: string
  content: any
  updatedAt: string
}

/**
 * 获取今日待办小组件数据
 */
export async function getTodayTasksWidgetData(): Promise<WidgetData> {
  try {
    const reminders = await api.listReminders({
      status: 'pending',
      limit: 5
    })

    const today = new Date()
    today.setHours(0, 0, 0, 0)
    const todayEnd = new Date(today)
    todayEnd.setHours(23, 59, 59, 999)

    const todayReminders = (reminders || []).filter((r: any) => {
      const whenAt = new Date(r.when_at)
      return whenAt >= today && whenAt <= todayEnd
    })

    return {
      type: WidgetType.TODAY_TASKS,
      title: '今日待办',
      content: {
        count: todayReminders.length,
        items: todayReminders.slice(0, 3).map((r: any) => ({
          id: r.id,
          text: r.text,
          time: r.when_at
        }))
      },
      updatedAt: new Date().toISOString()
    }
  } catch (error) {
    console.error('获取今日待办数据失败:', error)
    return {
      type: WidgetType.TODAY_TASKS,
      title: '今日待办',
      content: { count: 0, items: [] },
      updatedAt: new Date().toISOString()
    }
  }
}

/**
 * 获取知识卡片小组件数据
 */
export async function getKnowledgeCardWidgetData(): Promise<WidgetData> {
  try {
    // 获取需要复习的知识
    const reviewItems = await api.getReviewItems({
      limit: 1
    })

    if (reviewItems && reviewItems.length > 0) {
      const item = reviewItems[0]
      return {
        type: WidgetType.KNOWLEDGE_CARD,
        title: '知识复习',
        content: {
          question: item.question || item.content,
          answer: item.answer,
          nextReview: item.next_review_at
        },
        updatedAt: new Date().toISOString()
      }
    }

    return {
      type: WidgetType.KNOWLEDGE_CARD,
      title: '知识复习',
      content: {
        message: '暂无需要复习的内容'
      },
      updatedAt: new Date().toISOString()
    }
  } catch (error) {
    console.error('获取知识卡片数据失败:', error)
    return {
      type: WidgetType.KNOWLEDGE_CARD,
      title: '知识复习',
      content: { message: '加载失败' },
      updatedAt: new Date().toISOString()
    }
  }
}

/**
 * 获取联系人小组件数据
 */
export async function getContactsWidgetData(): Promise<WidgetData> {
  try {
    const people = await api.listPeople({
      limit: 5,
      sort: 'recent'
    })

    return {
      type: WidgetType.CONTACTS,
      title: '最近联系人',
      content: {
        items: (people || []).map((p: any) => ({
          id: p.id,
          name: p.name,
          avatar: p.avatar,
          lastContact: p.last_contact_at
        }))
      },
      updatedAt: new Date().toISOString()
    }
  } catch (error) {
    console.error('获取联系人数据失败:', error)
    return {
      type: WidgetType.CONTACTS,
      title: '最近联系人',
      content: { items: [] },
      updatedAt: new Date().toISOString()
    }
  }
}

/**
 * 获取统计小组件数据
 */
export async function getStatsWidgetData(): Promise<WidgetData> {
  try {
    // 获取今日统计
    const today = new Date()
    today.setHours(0, 0, 0, 0)

    const notes = await api.listNotes({ limit: 1000 })
    const reminders = await api.listReminders({ limit: 1000 })

    const todayNotes = (notes || []).filter((n: any) => {
      const createdAt = new Date(n.created_at)
      return createdAt >= today
    })

    const todayReminders = (reminders || []).filter((r: any) => {
      const whenAt = new Date(r.when_at)
      return whenAt >= today && whenAt <= new Date(today.getTime() + 24 * 60 * 60 * 1000)
    })

    return {
      type: WidgetType.STATS,
      title: '今日统计',
      content: {
        notesCreated: todayNotes.length,
        remindersScheduled: todayReminders.length,
        totalNotes: (notes || []).length,
        totalReminders: (reminders || []).length
      },
      updatedAt: new Date().toISOString()
    }
  } catch (error) {
    console.error('获取统计数据失败:', error)
    return {
      type: WidgetType.STATS,
      title: '今日统计',
      content: {
        notesCreated: 0,
        remindersScheduled: 0,
        totalNotes: 0,
        totalReminders: 0
      },
      updatedAt: new Date().toISOString()
    }
  }
}

/**
 * 获取小组件数据（统一接口）
 */
export async function getWidgetData(type: string): Promise<WidgetData | null> {
  switch (type) {
    case WidgetType.TODAY_TASKS:
      return getTodayTasksWidgetData()
    case WidgetType.KNOWLEDGE_CARD:
      return getKnowledgeCardWidgetData()
    case WidgetType.CONTACTS:
      return getContactsWidgetData()
    case WidgetType.STATS:
      return getStatsWidgetData()
    default:
      return null
  }
}

/**
 * 创建快速笔记（从小组件）
 */
export async function createQuickNoteFromWidget(text: string): Promise<boolean> {
  try {
    await api.createNote({
      content: text,
      title: text.substring(0, 50)
    })
    return true
  } catch (error) {
    console.error('创建快速笔记失败:', error)
    return false
  }
}

/**
 * 完成提醒（从小组件）
 */
export async function completeReminderFromWidget(reminderId: number): Promise<boolean> {
  try {
    await api.updateReminder(reminderId, {
      status: 'done'
    })
    return true
  } catch (error) {
    console.error('完成提醒失败:', error)
    return false
  }
}

