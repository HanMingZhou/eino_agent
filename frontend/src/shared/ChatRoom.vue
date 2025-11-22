<template>
  <div class="chat-background">
  <div class="chat-container">
    <div class="chat-header">
      <button class="back-btn" @click="$router.push('/')">
        <svg width="20" height="20" viewBox="0 0 20 20" fill="none">
          <path d="M12.5 15L7.5 10L12.5 5" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
        </svg>
      </button>
      <div class="chat-title">
        <span class="chat-icon">💬</span>
        {{ title }}
      </div>
      <div class="session-badge">
        🆔 {{ sessionId }}
      </div>
    </div>

    <div ref="scrollRef" class="messages-area">
      <template v-for="(m, idx) in messages" :key="idx">
        <div v-if="!m.hidden" class="msg-enter row" :class="{ right: m.role === 'user' }">
          <div :class="['avatar', m.role === 'user' ? 'avatar-user' : 'avatar-ai']">
            <span class="avatar-emoji">{{ m.role === 'user' ? '👤' : '✨' }}</span>
          </div>
          <div :class="['bubble', m.role]" style="white-space:pre-wrap; word-break:break-word;">
            <template v-if="m.role === 'thinking'">
              <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:8px;">
                <div style="display:flex;align-items:center;gap:6px;color:var(--muted);font-size:12px;">
                  <span class="dot" v-if="thinkingActive && idx === currentThinkingIndex" />
                  <span>{{ (thinkingActive && idx === currentThinkingIndex) ? '💭 正在思考中…' : '💭 思考过程' }}</span>
                </div>
                <button class="link-btn" @click.prevent="toggleThinking(idx)">{{ expandedThinking.has(idx) ? '收起 ▲' : '展开 ▼' }}</button>
              </div>
              <div class="thinking-text thinking-content" :class="{ 'collapsed': !expandedThinking.has(idx) }">{{ m.content }}</div>
            </template>
            <template v-else>
              {{ m.content }}
            </template>
            <div v-if="m.role === 'assistant' && lastThinkingContent" class="bubble-tools">
              <button class="link-btn" @click="showThinking=true">查看思考</button>
            </div>
          </div>
        </div>
      </template>

      <!-- 思考弹窗 -->
      <div v-if="showThinking" class="overlay" @click.self="showThinking=false">
        <div class="modal">
          <h4>思考内容</h4>
          <pre>{{ lastThinkingContent }}</pre>
          <div style="text-align:right; margin-top:8px;">
            <button class="btn" @click="showThinking=false">关闭</button>
          </div>
        </div>
      </div>
    </div>

    <form @submit.prevent="onSend" class="chat-input-form">
      <input class="input" :disabled="loading" v-model="input" :placeholder="loading ? '✨ AI 正在思考中...' : '💭 说点什么吧~'" />
      <button class="btn" :disabled="!input.trim() || loading" type="submit">
        <span v-if="!loading">发送 ✈️</span>
        <span v-else>⏳</span>
      </button>
    </form>
  </div>
  </div>
</template>

<script setup>
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { API_BASE } from '../utils/config.js'
import { generateSessionId } from '../utils/session.js'
import { decodeLatin1Utf8 } from '../utils/encoding.js'

const props = defineProps({
  title: { type: String, default: 'Chat' },
  endpoint: { type: String, required: true }
})

const input = ref('')
const messages = ref([])
const sessionId = ref('')
const loading = ref(false)
const scrollRef = ref(null)

let es = null
let currentThinkingIndex = -1
let currentAssistantIndex = -1
const thinkingActive = ref(false)
const expandedThinking = ref(new Set())
const lastThinkingContent = ref('')
const showThinking = ref(false)

// 打字机相关
let typingTimer = null
let typingBuffer = ''
const TYPING_TICK_MS = 20
const TYPING_CHARS_PER_TICK = 4

function ensureTypingTimer() {
  if (typingTimer) return
  typingTimer = setInterval(() => {
    if (!typingBuffer || currentAssistantIndex === -1) {
      if (!loading.value && !typingBuffer) {
        clearInterval(typingTimer)
        typingTimer = null
      }
      return
    }
    const take = typingBuffer.slice(0, TYPING_CHARS_PER_TICK)
    typingBuffer = typingBuffer.slice(TYPING_CHARS_PER_TICK)
    const cur = messages.value[currentAssistantIndex]
    if (cur && cur.role === 'assistant') cur.content += take
    requestAnimationFrame(scrollToBottom)
  }, TYPING_TICK_MS)
}

function collapseThinking() {
  if (currentThinkingIndex !== -1) {
    // 直接隐藏思考气泡
    const msg = messages.value[currentThinkingIndex]
    if (msg && msg.role === 'thinking') msg.hidden = true
    const set = new Set(expandedThinking.value)
    set.delete(currentThinkingIndex)
    expandedThinking.value = set
  }
}

const bubbleStyle = (role) => ({
  display: 'flex',
  gap: '8px',
  alignItems: 'flex-start',
  maxWidth: '90%',
  marginLeft: (role === 'assistant' || role === 'thinking') ? '0' : 'auto',
  marginRight: (role === 'assistant' || role === 'thinking') ? 'auto' : '0',
  background: 'var(--panel)',
  border: '1px solid var(--border)',
  borderRadius: (role === 'assistant' || role === 'thinking') ? '12px 12px 12px 4px' : '12px 12px 4px 12px',
  padding: '10px 12px'
})

const scrollToBottom = (smooth = false) => {
  const el = scrollRef.value
  if (!el) return
  
  if (smooth) {
    el.scrollTo({
      top: el.scrollHeight,
      behavior: 'smooth'
    })
  } else {
    el.scrollTop = el.scrollHeight
  }
}

// 检查是否已经在底部附近
const isNearBottom = () => {
  const el = scrollRef.value
  if (!el) return true
  const threshold = 100 // 距离底部100px内认为是在底部
  return el.scrollHeight - el.scrollTop - el.clientHeight < threshold
}

watch(messages, () => {
  // 只有当用户已经在底部附近时，才自动滚动
  if (isNearBottom()) {
    requestAnimationFrame(() => scrollToBottom(false))
  }
}, { deep: true })

function startSSE(query) {
  if (es) {
    es.close()
    es = null
  }
  loading.value = true

  const url = `${API_BASE}${props.endpoint}?query=${encodeURIComponent(query)}&session_id=${encodeURIComponent(sessionId.value)}`
  es = new EventSource(url)
  thinkingActive.value = false

  es.onmessage = (evt) => {
    try {
      const raw = evt.data || '{}'
      const fixed = decodeLatin1Utf8(raw)
      const data = JSON.parse(fixed)
      if (data.done) {
        loading.value = false
        es && es.close()
        es = null
        // 结束思考占位
        // 安全兜底：若还存在思考气泡，隐藏之
        if (currentThinkingIndex !== -1) {
          const msg = messages.value[currentThinkingIndex]
          if (msg && msg.role === 'thinking') msg.hidden = true
        }
        currentThinkingIndex = -1
        thinkingActive.value = false
        // 完整结束后滚到底
        requestAnimationFrame(scrollToBottom)
        return
      }
      const content = decodeLatin1Utf8(data.content || '')

      if (data.thinking === true) {
        // 流式思考内容
        if (currentThinkingIndex === -1) {
          messages.value.push({ role: 'thinking', content })
          currentThinkingIndex = messages.value.length - 1
          thinkingActive.value = true
          expandedThinking.value.add(currentThinkingIndex)
        } else {
          const cur = messages.value[currentThinkingIndex]
          if (cur && cur.role === 'thinking') cur.content += content
        }
        // 记录最新思考全文
        lastThinkingContent.value += content
        return
      }

      // 输出正式回答（非思考）
      if (thinkingActive.value) thinkingActive.value = false
      // 接收到第一段非思考内容时，自动折叠思考区
      collapseThinking()
      if (currentAssistantIndex === -1) {
        messages.value.push({ role: 'assistant', content: '' })
        currentAssistantIndex = messages.value.length - 1
      } else {
        // 已有回答气泡，继续往下打字
      }
      // 将本次片段放入缓冲，按速率输出
      typingBuffer += content
      ensureTypingTimer()

      // 一旦开始输出答案，清除思考占位（可保留历史思考文本，不删除）
      currentThinkingIndex = -1
    } catch (e) {
      // ignore parse errors
    }
  }

  es.onerror = () => {
    loading.value = false
    es && es.close()
    es = null
  }
}

function onSend() {
  const q = input.value.trim()
  if (!q || loading.value) return
  messages.value.push({ role: 'user', content: q })
  input.value = ''
  // 重置索引
  currentThinkingIndex = -1
  currentAssistantIndex = -1
  thinkingActive.value = false
  expandedThinking.value = new Set()
  // 清理打字机状态
  typingBuffer = ''
  if (typingTimer) { clearInterval(typingTimer); typingTimer = null }
  lastThinkingContent.value = ''
  startSSE(q)
}

function toggleThinking(idx) {
  const set = new Set(expandedThinking.value)
  if (set.has(idx)) set.delete(idx)
  else set.add(idx)
  expandedThinking.value = set
}

onMounted(() => {
  sessionId.value = generateSessionId()
})

onUnmounted(() => {
  es && es.close()
  es = null
})
</script>

<style scoped>
.chat-background {
  background: linear-gradient(135deg, #fff5f7 0%, #ffe8f0 50%, #fff0f8 100%);
  margin: -16px -16px 0 -16px;
  width: 100vw;
  position: relative;
  left: 50%;
  right: 50%;
  margin-left: -50vw;
  margin-right: -50vw;
  min-height: 100vh;
  display: flex;
  justify-content: center;
}

.chat-container {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  overflow: hidden;
  max-width: 980px;
  width: 100%;
  padding: 16px;
}

.chat-header {
  padding: 20px 0 16px 0;
  border-bottom: none;
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: transparent;
  gap: 1rem;
}

.back-btn {
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: white;
  border: 1px solid var(--border);
  border-radius: 50%;
  color: var(--muted);
  cursor: pointer;
  transition: all 0.2s;
  flex-shrink: 0;
  padding: 0;
}

.back-btn:hover {
  background: var(--panel);
  border-color: var(--primary);
  color: var(--primary);
  transform: scale(1.05);
}

.back-btn svg {
  flex-shrink: 0;
}

.chat-title {
  font-weight: 700;
  font-size: 16px;
  color: var(--primary);
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
}

.chat-icon {
  font-size: 20px;
}

.session-badge {
  color: var(--muted);
  font-size: 12px;
  background: rgba(255, 255, 255, 0.6);
  padding: 6px 12px;
  border-radius: 15px;
  border: 1px solid var(--border);
}

.messages-area {
  flex: 1;
  overflow: auto;
  padding: 20px 0;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.chat-input-form {
  padding: 16px 0 0 0;
  border-top: none;
  display: flex;
  gap: 12px;
  background: transparent;
}

.row { display:flex; align-items:flex-start; gap:12px; }
.row.right { flex-direction: row-reverse; }

/* 头像样式 */
.avatar {
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  position: relative;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.avatar:hover {
  transform: scale(1.1) rotate(5deg);
}

.avatar-ai {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  animation: aiGlow 3s ease-in-out infinite;
}

.avatar-user {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
}

.avatar-emoji {
  filter: drop-shadow(0 1px 2px rgba(0, 0, 0, 0.2));
}

@keyframes aiGlow {
  0%, 100% {
    box-shadow: 0 2px 8px rgba(102, 126, 234, 0.3), 0 0 20px rgba(102, 126, 234, 0.2);
  }
  50% {
    box-shadow: 0 2px 12px rgba(118, 75, 162, 0.4), 0 0 30px rgba(118, 75, 162, 0.3);
  }
}
.bubble { 
  max-width: 70%; 
  padding: 14px 18px; 
  border-radius: 20px; 
  font-size: 14px; 
  line-height: 1.7; 
  position: relative;
  animation: bubbleIn 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

@keyframes bubbleIn {
  from {
    opacity: 0;
    transform: scale(0.95) translateY(10px);
  }
  to {
    opacity: 1;
    transform: scale(1) translateY(0);
  }
}

.bubble.assistant, .bubble.thinking { 
  background: linear-gradient(135deg, #fff0f5 0%, #ffe8f0 100%);
  border: 2px solid var(--border); 
  color: var(--text);
  box-shadow: 0 2px 8px rgba(255, 107, 157, 0.08);
}

.row.right .bubble.user { 
  background: linear-gradient(135deg, #ff6b9d 0%, #ff8fab 100%);
  color: #fff; 
  border: none;
  box-shadow: 0 4px 12px rgba(255, 107, 157, 0.25);
}
.thinking-content {
  max-height: 300px;
  overflow: auto;
  padding: 12px;
  background: rgba(255, 255, 255, 0.5);
  border-radius: 8px;
  font-size: 13px;
  line-height: 1.6;
  color: var(--muted);
  transition: all 0.3s ease;
}

.thinking-content.collapsed {
  max-height: 0;
  overflow: hidden;
  padding: 0;
  margin: 0;
  opacity: 0;
}

/* 思考弹窗 */
.overlay { position: fixed; inset: 0; background: rgba(0,0,0,.4); display: grid; place-items: center; z-index: 1000; }
.modal { 
  width: min(760px, 92vw); 
  max-height: 72vh; 
  overflow: auto; 
  background: var(--panel); 
  border: 1px solid var(--border); 
  border-radius: 8px; 
  padding: 20px; 
  box-shadow: 0 4px 20px rgba(0,0,0,.1);
}
.modal h4 { margin: 0 0 12px 0; font-size: 16px; }
.modal pre { white-space: pre-wrap; word-break: break-word; font-family: inherit; font-size: 13px; color: var(--muted); }
.bubble-tools { margin-top: 8px; display:flex; gap:8px; }
.link-btn { background: transparent; color: var(--primary); border: none; padding: 0; cursor: pointer; font-size: 12px; text-decoration: underline; }
.link-btn:hover { color: var(--text); }
</style>

