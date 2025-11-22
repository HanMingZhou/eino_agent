<template>
  <div class="financial-background">
  <div class="financial-analysis">
    <!-- 顶部导航栏 -->
    <div class="chat-header">
      <button class="back-btn" @click="$router.push('/')">
        <svg width="20" height="20" viewBox="0 0 20 20" fill="none">
          <path d="M12.5 15L7.5 10L12.5 5" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
        </svg>
      </button>
      <div class="chat-title">
        <span class="chat-icon">📊</span>
        AI 金融分析助手
      </div>
      <div class="market-status">
        <span class="status-dot"></span>
        <span>实时数据</span>
      </div>
    </div>

    <!-- 消息区域 -->
    <div class="messages-area">
        <!-- 消息列表 -->
        <div class="messages" ref="messagesContainer">
          <!-- 欢迎消息 -->
          <div v-if="messages.length === 0" class="welcome-message">
            <div class="welcome-header">
              <h2 class="welcome-title">AI 金融分析助手</h2>
              <p class="welcome-subtitle">实时数据 · 专业分析 · 智能决策</p>
            </div>
            
            <div class="feature-cards">
              <div class="feature-card">
                <div class="feature-icon">�</div>
                <h4>实时行情</h4>
                <p>美股A股实时数据</p>
              </div>
              <div class="feature-card">
                <div class="feature-icon">🎯</div>
                <h4>深度分析</h4>
                <p>多维度专业解读</p>
              </div>
              <div class="feature-card">
                <div class="feature-icon">💡</div>
                <h4>智能建议</h4>
                <p>AI驱动投资洞察</p>
              </div>
            </div>
            
            <div class="quick-start">
              <h3 class="quick-start-title">快速开始</h3>
              <div class="example-grid">
                <button class="example-card" @click="sendQuery('分析当前美股市场走势')">
                  <div class="example-icon">🇺🇸</div>
                  <div class="example-content">
                    <div class="example-title">美股市场</div>
                    <div class="example-desc">分析当前走势</div>
                  </div>
                  <div class="example-arrow">→</div>
                </button>
                
                <button class="example-card" @click="sendQuery('茅台股票最新动态')">
                  <div class="example-icon">🇨🇳</div>
                  <div class="example-content">
                    <div class="example-title">A股分析</div>
                    <div class="example-desc">茅台最新动态</div>
                  </div>
                  <div class="example-arrow">→</div>
                </button>
                
                <button class="example-card" @click="sendQuery('纳斯达克指数技术分析')">
                  <div class="example-icon">📊</div>
                  <div class="example-content">
                    <div class="example-title">技术分析</div>
                    <div class="example-desc">纳斯达克指数</div>
                  </div>
                  <div class="example-arrow">→</div>
                </button>
                
                <button class="example-card" @click="sendQuery('全球市场对比分析')">
                  <div class="example-icon">🌍</div>
                  <div class="example-content">
                    <div class="example-title">全球对比</div>
                    <div class="example-desc">市场联动分析</div>
                  </div>
                  <div class="example-arrow">→</div>
                </button>
              </div>
            </div>
            
            <div class="disclaimer-box">
              <svg class="disclaimer-icon" width="16" height="16" viewBox="0 0 16 16" fill="none">
                <path d="M8 1.5C4.41 1.5 1.5 4.41 1.5 8C1.5 11.59 4.41 14.5 8 14.5C11.59 14.5 14.5 11.59 14.5 8C14.5 4.41 11.59 1.5 8 1.5ZM8 11C7.45 11 7 10.55 7 10C7 9.45 7.45 9 8 9C8.55 9 9 9.45 9 10C9 10.55 8.55 11 8 11ZM9 7.5C9 7.78 8.78 8 8.5 8H7.5C7.22 8 7 7.78 7 7.5V5.5C7 5.22 7.22 5 7.5 5H8.5C8.78 5 9 5.22 9 5.5V7.5Z" fill="currentColor"/>
              </svg>
              <span>投资有风险，本工具提供的信息仅供参考，不构成投资建议</span>
            </div>
          </div>

          <!-- 聊天消息 -->
          <div 
            v-for="(msg, index) in messages" 
            :key="index"
            :class="['message', msg.role]"
          >
            <div class="message-avatar">
              <span v-if="msg.role === 'user'">👤</span>
              <span v-else>✨</span>
            </div>
            <div class="message-content">
              <!-- 如果是 assistant 且内容为空且正在加载，显示加载动画 -->
              <div v-if="msg.role === 'assistant' && !msg.content && isLoading" class="typing-indicator">
                <span></span>
                <span></span>
                <span></span>
              </div>
              <div v-else class="message-text" v-html="formatMessage(msg.content)"></div>
              
              <!-- 导出按钮（仅对 assistant 消息且有内容时显示） -->
              <div v-if="msg.role === 'assistant' && msg.content" class="export-actions">
                <button 
                  @click="generatePDF(msg.content, index)" 
                  class="export-btn pdf-btn"
                  :disabled="msg.generating"
                >
                  <svg width="16" height="16" viewBox="0 0 16 16" fill="none">
                    <path d="M4 2H12C12.5523 2 13 2.44772 13 3V13C13 13.5523 12.5523 14 12 14H4C3.44772 14 3 13.5523 3 13V3C3 2.44772 3.44772 2 4 2Z" stroke="currentColor" stroke-width="1.5"/>
                    <path d="M6 6H10M6 9H10" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/>
                  </svg>
                  <span v-if="!msg.generating">生成 PDF</span>
                  <span v-else>生成中...</span>
                </button>
                
                <button 
                  v-if="msg.pdfPath" 
                  @click="downloadPDF(msg.pdfPath, msg.pdfFileName)" 
                  class="export-btn download-btn"
                >
                  <svg width="16" height="16" viewBox="0 0 16 16" fill="none">
                    <path d="M8 2V10M8 10L5 7M8 10L11 7" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>
                    <path d="M3 12V13C3 13.5523 3.44772 14 4 14H12C12.5523 14 13 13.5523 13 13V12" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/>
                  </svg>
                  下载 PDF
                </button>
              </div>
            </div>
          </div>
      </div>
    </div>

    <!-- 输入区域 -->
    <div class="input-area">
      <div class="input-container">
        <textarea
          v-model="userInput"
          @keydown.enter.prevent="handleEnter"
          placeholder="请输入您想了解的市场信息，例如：分析特斯拉股票走势..."
          rows="1"
          ref="textarea"
        ></textarea>
        <button 
          @click="sendMessage" 
          :disabled="!userInput.trim() || isLoading"
          class="send-btn"
        >
          <svg v-if="!isLoading" viewBox="0 0 24 24" fill="none" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 19l9 2-9-18-9 18 9-2zm0 0v-8" />
          </svg>
          <span v-else class="spinner"></span>
        </button>
      </div>
      <div class="input-hint">
        按 Enter 发送，Shift + Enter 换行
      </div>
    </div>
  </div>
  </div>
</template>

<script setup>
import { ref, nextTick, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import axios from 'axios'
import { API_BASE } from '../utils/config.js'

const route = useRoute()

// 数据
const messages = ref([])
const userInput = ref('')
const isLoading = ref(false)
const messagesContainer = ref(null)
const textarea = ref(null)

// 方法
const sendQuery = (query) => {
  userInput.value = query
  sendMessage()
}

const handleEnter = (e) => {
  if (e.shiftKey) {
    return // 允许 Shift+Enter 换行
  }
  sendMessage()
}

const sendMessage = async () => {
  // 防止重复发送
  if (!userInput.value.trim() || isLoading.value) {
    console.log('Blocked: empty input or already loading')
    return
  }

  const query = userInput.value.trim()
  userInput.value = ''

  // 设置加载状态，防止重复点击
  isLoading.value = true
  console.log('sendMessage called with query:', query)

  // 添加用户消息
  messages.value.push({
    role: 'user',
    content: query,
    time: getCurrentTime()
  })

  // 滚动到底部
  await nextTick()
  scrollToBottom()
  
  try {
    const sessionId = getSessionId()
    const url = `${API_BASE}/financialAnalysis?query=${encodeURIComponent(query)}&session_id=${encodeURIComponent(sessionId)}`
    console.log('Fetching:', url)
    const response = await fetch(url, {
      method: 'GET'
    })

    if (!response.ok) {
      throw new Error('Network response was not ok')
    }

    // 创建助手消息
    const assistantMessage = {
      role: 'assistant',
      content: '',
      time: getCurrentTime()
    }
    console.log('Creating assistant message')
    messages.value.push(assistantMessage)

    // 读取流式响应
    const reader = response.body.getReader()
    const decoder = new TextDecoder()

    while (true) {
      const { done, value } = await reader.read()
      if (done) break

      const chunk = decoder.decode(value)
      const lines = chunk.split('\n')

      for (const line of lines) {
        if (line.startsWith('data: ')) {
          try {
            const data = JSON.parse(line.slice(6))
            if (data.content) {
              // 财经分析返回的是完整内容，直接替换而不是累加
              assistantMessage.content = data.content
              await nextTick()
              // 只有在底部附近时才自动滚动
              if (isNearBottom()) {
                scrollToBottom()
              }
            }
            if (data.done) {
              break
            }
          } catch (e) {
            console.error('Parse error:', e)
          }
        }
      }
    }
  } catch (error) {
    console.error('Error:', error)
    messages.value.push({
      role: 'assistant',
      content: '抱歉，请求失败了。请检查后端服务是否正常运行。',
      time: getCurrentTime()
    })
  } finally {
    isLoading.value = false
    await nextTick()
    scrollToBottom()
  }
}

const formatMessage = (content) => {
  // 简单的 Markdown 格式化
  let formatted = content
    // 加粗
    .replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>')
    // 标题
    .replace(/^### (.*$)/gim, '<h3>$1</h3>')
    .replace(/^## (.*$)/gim, '<h2>$1</h2>')
    .replace(/^# (.*$)/gim, '<h1>$1</h1>')
    // 列表
    .replace(/^\- (.*$)/gim, '<li>$1</li>')
    // 换行
    .replace(/\n/g, '<br>')
  
  return formatted
}

const getCurrentTime = () => {
  const now = new Date()
  return `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}`
}

const getSessionId = () => {
  let sessionId = localStorage.getItem('financial_session_id')
  if (!sessionId) {
    sessionId = 'session_' + Date.now() + '_' + Math.random().toString(36).substr(2, 9)
    localStorage.setItem('financial_session_id', sessionId)
  }
  return sessionId
}

// PDF 生成方法
const generatePDF = async (content, messageIndex) => {
  try {
    // 设置生成状态
    messages.value[messageIndex].generating = true
    
    const response = await axios.post(`${API_BASE}/generatePDF`, {
      content: content,
      title: '财经分析报告',
      filename: `financial_analysis_${Date.now()}`,
      author: 'AI财经分析助手',
      subject: '财经市场分析'
    })
    
    if (response.data.success) {
      // 保存 PDF 路径到消息对象
      messages.value[messageIndex].pdfPath = response.data.file_path
      messages.value[messageIndex].pdfFileName = response.data.file_name
      
      // 显示成功提示
      alert('PDF 生成成功！点击"下载 PDF"按钮下载文件。')
    } else {
      alert('PDF 生成失败：' + response.data.message)
    }
  } catch (error) {
    console.error('PDF generation error:', error)
    alert('PDF 生成失败，请稍后重试')
  } finally {
    messages.value[messageIndex].generating = false
  }
}

// PDF 下载方法
const downloadPDF = async (filePath, fileName) => {
  try {
    const response = await axios.post(`${API_BASE}/downloadFile`, {
      file_path: filePath
    }, {
      responseType: 'blob'
    })
    
    // 创建下载链接
    const url = window.URL.createObjectURL(new Blob([response.data]))
    const link = document.createElement('a')
    link.href = url
    link.setAttribute('download', fileName || 'financial_analysis.pdf')
    document.body.appendChild(link)
    link.click()
    link.remove()
    window.URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Download error:', error)
    alert('下载失败，请稍后重试')
  }
}

const scrollToBottom = (smooth = false) => {
  if (!messagesContainer.value) return
  
  if (smooth) {
    messagesContainer.value.scrollTo({
      top: messagesContainer.value.scrollHeight,
      behavior: 'smooth'
    })
  } else {
    messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
  }
}

// 检查是否已经在底部附近
const isNearBottom = () => {
  if (!messagesContainer.value) return true
  const el = messagesContainer.value
  const threshold = 100 // 距离底部100px内认为是在底部
  return el.scrollHeight - el.scrollTop - el.clientHeight < threshold
}

// 自动调整 textarea 高度
onMounted(() => {
  if (textarea.value) {
    textarea.value.addEventListener('input', () => {
      textarea.value.style.height = 'auto'
      textarea.value.style.height = textarea.value.scrollHeight + 'px'
    })
  }
  
  // 检查 URL 参数，如果有查询则自动发送
  const query = route.query.q
  if (query) {
    userInput.value = query
    nextTick(() => {
      sendMessage()
    })
  }
})
</script>

<style scoped>
.financial-background {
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

.financial-analysis {
  display: flex;
  flex-direction: column;
  min-height: calc(100vh - 140px);
  max-width: 980px;
  width: 100%;
  padding: 16px;
}

/* 顶部导航栏 */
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

.market-status {
  color: var(--muted);
  font-size: 12px;
  background: rgba(255, 255, 255, 0.6);
  padding: 6px 12px;
  border-radius: 15px;
  border: 1px solid var(--border);
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.status-dot {
  width: 8px;
  height: 8px;
  background: #10b981;
  border-radius: 50%;
  animation: pulse 2s infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.5; }
}

/* 消息区域 */
.messages-area {
  flex: 1;
  overflow: auto;
  padding: 20px 0;
  display: flex;
  flex-direction: column;
}

.messages {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

/* 欢迎消息 */
.welcome-message {
  max-width: 800px;
  margin: 0 auto;
  padding: 2rem;
}

.welcome-header {
  text-align: center;
  margin-bottom: 3rem;
}

.welcome-title {
  font-size: 2.5rem;
  font-weight: 800;
  background: linear-gradient(135deg, #667eea, #764ba2);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  margin: 0 0 0.75rem 0;
}

.welcome-subtitle {
  font-size: 1.125rem;
  color: #6b7280;
  margin: 0;
  font-weight: 500;
}

.feature-cards {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 1.5rem;
  margin-bottom: 3rem;
}

.feature-card {
  background: linear-gradient(135deg, rgba(102, 126, 234, 0.05), rgba(118, 75, 162, 0.05));
  border: 1px solid rgba(102, 126, 234, 0.1);
  border-radius: 16px;
  padding: 2rem 1.5rem;
  text-align: center;
  transition: all 0.3s ease;
}

.feature-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 12px 24px rgba(102, 126, 234, 0.15);
  border-color: rgba(102, 126, 234, 0.3);
}

.feature-icon {
  font-size: 2.5rem;
  margin-bottom: 1rem;
  display: block;
}

.feature-card h4 {
  font-size: 1.125rem;
  font-weight: 600;
  color: #1f2937;
  margin: 0 0 0.5rem 0;
}

.feature-card p {
  font-size: 0.875rem;
  color: #6b7280;
  margin: 0;
}

.quick-start {
  margin-bottom: 2rem;
}

.quick-start-title {
  font-size: 1.25rem;
  font-weight: 700;
  color: #1f2937;
  margin: 0 0 1.5rem 0;
  text-align: center;
}

.example-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 1rem;
}

.example-card {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 1.25rem 1.5rem;
  background: white;
  border: 2px solid #e5e7eb;
  border-radius: 16px;
  cursor: pointer;
  transition: all 0.3s ease;
  text-align: left;
}

.example-card:hover {
  border-color: #667eea;
  transform: translateY(-2px);
  box-shadow: 0 8px 20px rgba(102, 126, 234, 0.15);
}

.example-icon {
  font-size: 2rem;
  flex-shrink: 0;
}

.example-content {
  flex: 1;
}

.example-title {
  font-size: 1rem;
  font-weight: 600;
  color: #1f2937;
  margin-bottom: 0.25rem;
}

.example-desc {
  font-size: 0.875rem;
  color: #6b7280;
}

.example-arrow {
  font-size: 1.5rem;
  color: #667eea;
  transition: transform 0.3s ease;
  flex-shrink: 0;
}

.example-card:hover .example-arrow {
  transform: translateX(4px);
}

.disclaimer-box {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 1rem 1.25rem;
  background: linear-gradient(135deg, rgba(251, 191, 36, 0.1), rgba(245, 158, 11, 0.1));
  border: 1px solid rgba(251, 191, 36, 0.3);
  border-radius: 12px;
  font-size: 0.875rem;
  color: #92400e;
}

.disclaimer-icon {
  flex-shrink: 0;
  color: #f59e0b;
}

/* 消息样式 */
.message {
  display: flex;
  align-items: flex-start;
  gap: 1rem;
  margin-bottom: 1.5rem;
  animation: slideIn 0.3s ease-out;
}

.message.user {
  flex-direction: row-reverse;
}

@keyframes slideIn {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.message-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.25rem;
  flex-shrink: 0;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.message-avatar:hover {
  transform: scale(1.1) rotate(5deg);
}

.message.user .message-avatar {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
}

.message.assistant .message-avatar {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  animation: aiGlow 3s ease-in-out infinite;
}

@keyframes aiGlow {
  0%, 100% {
    box-shadow: 0 2px 8px rgba(102, 126, 234, 0.3), 0 0 20px rgba(102, 126, 234, 0.2);
  }
  50% {
    box-shadow: 0 2px 12px rgba(118, 75, 162, 0.4), 0 0 30px rgba(118, 75, 162, 0.3);
  }
}

.message-content {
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

.message.user .message-content {
  background: linear-gradient(135deg, #ff6b9d 0%, #ff8fab 100%);
  color: #fff;
  border: none;
  box-shadow: 0 4px 12px rgba(255, 107, 157, 0.25);
}

.message.assistant .message-content {
  background: linear-gradient(135deg, #fff0f5 0%, #ffe8f0 100%);
  border: 2px solid var(--border);
  color: var(--text);
  box-shadow: 0 2px 8px rgba(255, 107, 157, 0.08);
}

.message-text {
  line-height: 1.6;
  word-wrap: break-word;
}

.message-text :deep(h1),
.message-text :deep(h2),
.message-text :deep(h3) {
  margin: 1rem 0 0.5rem 0;
  font-weight: 600;
}

.message-text :deep(strong) {
  font-weight: 600;
  color: #374151;
}

.message.user .message-text :deep(strong) {
  color: white;
  font-weight: 700;
}

.message-text :deep(li) {
  margin-left: 1.5rem;
  margin-bottom: 0.25rem;
}

.message-time {
  font-size: 0.75rem;
  color: #9ca3af;
  margin-top: 0.5rem;
}

.message.user .message-time {
  color: rgba(255, 255, 255, 0.7);
}

/* 输入区域 */
.input-area {
  padding: 16px 0 0 0;
  background: transparent;
  border-top: none;
}

.input-container {
  display: flex;
  gap: 1rem;
  align-items: flex-end;
}

.input-container textarea {
  flex: 1;
  padding: 1rem;
  border: 2px solid #e5e7eb;
  border-radius: 12px;
  font-size: 0.9375rem;
  font-family: inherit;
  resize: none;
  max-height: 150px;
  transition: border-color 0.2s;
}

.input-container textarea:focus {
  outline: none;
  border-color: #667eea;
}

.send-btn {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  background: var(--primary);
  border: none;
  color: white;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s;
  flex-shrink: 0;
}

.send-btn:hover:not(:disabled) {
  transform: scale(1.05);
}

.send-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.send-btn svg {
  width: 24px;
  height: 24px;
}

.input-hint {
  font-size: 0.75rem;
  color: #9ca3af;
  margin-top: 0.5rem;
}

/* 加载动画 */
.typing-indicator {
  display: flex;
  gap: 0.25rem;
  padding: 0.5rem 0;
}

.typing-indicator span {
  width: 8px;
  height: 8px;
  background: #9ca3af;
  border-radius: 50%;
  animation: typing 1.4s infinite;
}

.typing-indicator span:nth-child(2) {
  animation-delay: 0.2s;
}

.typing-indicator span:nth-child(3) {
  animation-delay: 0.4s;
}

@keyframes typing {
  0%, 60%, 100% {
    transform: translateY(0);
  }
  30% {
    transform: translateY(-10px);
  }
}

.spinner {
  width: 20px;
  height: 20px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-top-color: white;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

/* 导出按钮样式 */
.export-actions {
  display: flex;
  gap: 0.5rem;
  margin-top: 0.75rem;
  padding-top: 0.75rem;
  border-top: 1px solid rgba(0, 0, 0, 0.05);
}

.export-btn {
  display: flex;
  align-items: center;
  gap: 0.375rem;
  padding: 0.5rem 0.875rem;
  font-size: 0.875rem;
  font-weight: 500;
  border-radius: 0.5rem;
  border: 1px solid;
  cursor: pointer;
  transition: all 0.2s;
}

.export-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.pdf-btn {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border-color: transparent;
}

.pdf-btn:hover:not(:disabled) {
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.4);
}

.pdf-btn:active:not(:disabled) {
  transform: translateY(0);
}

.download-btn {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
  color: white;
  border-color: transparent;
}

.download-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(245, 87, 108, 0.4);
}

.download-btn:active {
  transform: translateY(0);
}

.export-btn svg {
  flex-shrink: 0;
}

/* 滚动条样式 */
.messages::-webkit-scrollbar {
  width: 6px;
}

.messages::-webkit-scrollbar-track {
  background: transparent;
}

.messages::-webkit-scrollbar-thumb {
  background: #d1d5db;
  border-radius: 3px;
}

.messages::-webkit-scrollbar-thumb:hover {
  background: #9ca3af;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .main-content {
    padding: 1rem;
  }
  
  .chat-area {
    height: calc(100vh - 140px);
    border-radius: 16px;
  }
  
  .messages {
    padding: 1rem;
  }
  
  .welcome-message {
    padding: 1.5rem 1rem;
  }
  
  .welcome-icon-wrapper {
    width: 100px;
    height: 100px;
  }
  
  .welcome-icon {
    font-size: 3rem;
  }
  
  .welcome-title {
    font-size: 2rem;
  }
  
  .feature-cards {
    grid-template-columns: 1fr;
    gap: 1rem;
  }
  
  .example-grid {
    grid-template-columns: 1fr;
  }
}
</style>
