<script setup lang="ts">
import { nextTick, ref } from 'vue'

interface ChatMessage {
  id: number
  role: 'user' | 'assistant'
  content: string
}

const messages = ref<ChatMessage[]>([])
const input = ref('')
const sending = ref(false)
const error = ref('')
const listEl = ref<HTMLElement | null>(null)
const sessionId = crypto.randomUUID()
let nextId = 0

async function scrollToBottom() {
  await nextTick()
  if (listEl.value) {
    listEl.value.scrollTop = listEl.value.scrollHeight
  }
}

async function send() {
  const text = input.value.trim()
  if (!text || sending.value) return

  messages.value.push({ id: nextId++, role: 'user', content: text })
  input.value = ''
  sending.value = true
  error.value = ''
  await scrollToBottom()

  try {
    const res = await fetch('/api/chat', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ sessionId, message: text }),
    })
    if (!res.ok) {
      throw new Error(`请求失败（${res.status}）`)
    }
    const data = (await res.json()) as { reply: string }
    messages.value.push({ id: nextId++, role: 'assistant', content: data.reply })
  } catch (e) {
    error.value = e instanceof Error ? e.message : '请求失败，请稍后重试'
  } finally {
    sending.value = false
    await scrollToBottom()
  }
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
    e.preventDefault()
    void send()
  }
}
</script>

<template>
  <div class="chat-page">
    <header class="chat-header">
      <h1>艾琳 · 酒馆老板娘</h1>
    </header>

    <main ref="listEl" class="message-list">
      <p v-if="messages.length === 0" class="empty-tip">推门走进酒馆，和老板娘艾琳打个招呼吧</p>

      <div v-for="msg in messages" :key="msg.id" class="message-row" :class="msg.role">
        <div class="bubble">{{ msg.content }}</div>
      </div>

      <div v-if="sending" class="message-row assistant">
        <div class="bubble typing">正在回复…</div>
      </div>

      <p v-if="error" class="error-tip">{{ error }}</p>
    </main>

    <footer class="composer">
      <textarea
        v-model="input"
        class="composer-input"
        rows="1"
        placeholder="输入消息，Enter 发送，Shift+Enter 换行"
        @keydown="onKeydown"
      ></textarea>
      <button class="send-btn" :disabled="sending || !input.trim()" @click="send">发送</button>
    </footer>
  </div>
</template>

<style scoped>
.chat-page {
  display: flex;
  flex-direction: column;
  height: 100%;
  max-width: 820px;
  margin: 0 auto;
  background: var(--panel-bg);
  border-left: 1px solid var(--border);
  border-right: 1px solid var(--border);
}

.chat-header {
  padding: 14px 20px;
  border-bottom: 1px solid var(--border);
}

.chat-header h1 {
  margin: 0;
  font-size: 17px;
  font-weight: 600;
}

.message-list {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 20px;
  overflow-y: auto;
}

.empty-tip {
  margin: auto;
  color: var(--text-muted);
  font-size: 14px;
}

.error-tip {
  margin: 0;
  color: var(--error);
  font-size: 13px;
  text-align: center;
}

.message-row {
  display: flex;
}

.message-row.user {
  justify-content: flex-end;
}

.message-row.assistant {
  justify-content: flex-start;
}

.bubble {
  max-width: 72%;
  padding: 10px 14px;
  border-radius: 14px;
  font-size: 14px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-word;
}

.user .bubble {
  color: var(--user-text);
  background: var(--user-bubble);
  border-bottom-right-radius: 4px;
}

.assistant .bubble {
  color: var(--assistant-text);
  background: var(--assistant-bubble);
  border-bottom-left-radius: 4px;
}

.bubble.typing {
  color: var(--text-muted);
}

.composer {
  display: flex;
  gap: 10px;
  padding: 14px 20px;
  border-top: 1px solid var(--border);
}

.composer-input {
  flex: 1;
  max-height: 140px;
  padding: 10px 12px;
  resize: none;
  color: var(--text);
  background: var(--page-bg);
  border: 1px solid var(--border);
  border-radius: 10px;
  outline: none;
  font: inherit;
  font-size: 14px;
  line-height: 1.5;
}

.composer-input:focus {
  border-color: var(--accent);
}

.send-btn {
  padding: 0 18px;
  color: #fff;
  background: var(--accent);
  border: none;
  border-radius: 10px;
  cursor: pointer;
  font: inherit;
  font-size: 14px;
}

.send-btn:hover:not(:disabled) {
  background: var(--accent-hover);
}

.send-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
