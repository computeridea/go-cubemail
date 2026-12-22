<script setup lang="ts">
/**
 * @component App
 * @description The root layout and orchestrator of the frontend application.
 * Manages global keyboard shortcuts, monitors the authentication state,
 * triggers background new-mail polling (10 min), and conditionally renders sub-views or modals.
 */

import { onMounted, onBeforeUnmount, watch } from 'vue'
import { useAuthStore } from './stores/auth'
import { useMailStore } from './stores/mail'
import { startNewMailPolling, stopNewMailPolling } from './utils/sse'
import { isThunderbirdTheme } from './utils/theme'
import { initWebPush, stopWebPush } from './utils/webpush'
import LoginView from './components/LoginView.vue'
import AppBar from './components/AppBar.vue'
import AppToolbar from './components/AppToolbar.vue'
import AppSidebar from './components/AppSidebar.vue'
import MailList from './components/MailList.vue'
import ReadingPane from './components/ReadingPane.vue'
import ContactsPane from './components/ContactsPane.vue'
import CalendarPane from './components/CalendarPane.vue'
import ComposerModal from './components/ComposerModal.vue'
import SourceViewer from './components/SourceViewer.vue'
import ContactModal from './components/ContactModal.vue'
import EventEditorModal from './components/EventEditorModal.vue'
import CalendarSidebar from './components/CalendarSidebar.vue'
import SettingsPane from './components/SettingsPane.vue'
import DialogModal from './components/DialogModal.vue'
import ToastContainer from './components/ToastContainer.vue'
import SpinnerIcon from './components/SpinnerIcon.vue'

/** Authentication state store instance */
const auth = useAuthStore()
/** Mail and application state store instance */
const mail = useMailStore()

/**
 * Handles global keydown shortcuts when input fields are not focused and
 * the mail composer is closed, like Thunderbird: J/K next/previous message,
 * N next unread, 1-5 message tags, S star, M read/unread, R reply,
 * Shift+R reply all, F forward, E archive, #/Delete delete, C compose.
 * Ctrl shortcuts: Ctrl+Shift+K focuses the quick filter, Ctrl+R reply,
 * Ctrl+Shift+R reply all, Ctrl+Shift+F forward.
 *
 * @param e - The keyboard event payload.
 */
function onKey(e) {
  const t = e.target as HTMLElement | null
  if (
    ['INPUT', 'TEXTAREA', 'SELECT'].includes(t?.tagName || '') ||
    t?.isContentEditable ||
    mail.composer !== null ||
    mail.sourceMail !== null
  )
    return

  // Ctrl/Meta combos (Thunderbird shortcuts). Ctrl+Shift+K works in every view.
  if (e.ctrlKey || e.metaKey) {
    const k = e.key.toLowerCase()
    if (e.shiftKey && k === 'k') {
      e.preventDefault()
      mail.focusQuickFilter()
    } else if (k === 'r') {
      e.preventDefault()
      if (e.shiftKey && !e.altKey) mail.replyAll()
      else if (!e.shiftKey) mail.reply()
    } else if (e.shiftKey && k === 'f') {
      e.preventDefault()
      mail.forward()
    }
    return
  }
  if (e.altKey || mail.view !== 'mail') return

  const list = mail.visibleMails
  const i = list.findIndex((m) => m.id === mail.selectedId)
  const key = e.key
  if (key === 'j' || key === 'k') {
    const next = key === 'j' ? list[Math.min(i + 1, list.length - 1)] : list[Math.max(i - 1, 0)]
    if (next) mail.selectMsg(next.id)
  } else if (key === 'n') {
    // Next unread message, wrapping around the list
    const order = [...list.slice(i + 1), ...list.slice(0, i + 1)]
    const next = order.find((m) => m.unread)
    if (next) mail.selectMsg(next.id)
  } else if (key >= '1' && key <= '5') {
    mail.toggleTag(`label${key}`)
  } else if (key === 's') mail.toggleStar()
  else if (key === 'm') mail.toggleRead()
  else if (key === 'r') {
    if (e.shiftKey) mail.replyAll()
    else mail.reply()
  } else if (key === 'f') mail.forward()
  else if (key === 'e') mail.archiveMail()
  else if (key === '#' || key === 'Delete') mail.deleteMail()
  else if (key === 'c') mail.compose()
}

/**
 * Watches the user authentication state to establish or tear down
 * the background new-mail polling connection and load inbox data from the API.
 */
watch(
  () => auth.isAuthenticated,
  async (authed) => {
    if (authed) {
      await mail.loadFromApi()
      startNewMailPolling(mail, auth)
      initWebPush() // non-blocking; silently skipped if push not configured
    } else {
      stopNewMailPolling()
      stopWebPush()
    }
  },
)

/**
 * Registers global keyboard listeners and initiates the session checks
 * when the component is mounted.
 */
onMounted(async () => {
  window.addEventListener('keydown', onKey)
  await auth.checkSession()
})

/**
 * Removes the global keyboard event listener and cleans up polling
 * timers before the component gets unmounted.
 */
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKey)
  stopNewMailPolling()
})
</script>

<template>
  <!-- Login page -->
  <LoginView v-if="!auth.isAuthenticated" />

  <!-- Loading screen -->
  <div v-else-if="mail.loading" class="flex flex-col h-full items-center justify-center bg-page gap-3">
    <SpinnerIcon />
    <span class="text-sm text-fg-muted">Caricamento casella di posta…</span>
  </div>

  <!-- Main app -->
  <div v-else class="flex flex-col h-full">
    <AppBar />
    <AppToolbar v-if="!isThunderbirdTheme" />

    <!-- Thunderbird mail view: folders on the left, message list above the reading pane -->
    <div
      class="grid flex-1 bg-page min-h-0"
      :style="{
        gridTemplateColumns:
          isThunderbirdTheme && mail.view === 'mail' ? '230px 1fr' : isThunderbirdTheme ? '230px 600px 1fr' : '220px 380px 1fr',
        gridTemplateRows: isThunderbirdTheme && mail.view === 'mail' ? 'minmax(0, 45%) minmax(0, 1fr)' : undefined,
      }"
    >
      <AppSidebar
        v-if="mail.view === 'mail' || mail.view === 'contacts' || mail.view === 'calendar' || mail.view === 'settings'"
        :style="isThunderbirdTheme && mail.view === 'mail' ? { gridColumn: '1', gridRow: '1 / 3' } : undefined"
      />

      <template v-if="mail.view === 'mail'">
        <MailList :style="isThunderbirdTheme ? { gridColumn: '2', gridRow: '1' } : undefined" />
        <ReadingPane :style="isThunderbirdTheme ? { gridColumn: '2', gridRow: '2' } : undefined" />
      </template>
      <ContactsPane v-else-if="mail.view === 'contacts'" style="grid-column: 2/4" />
      <template v-else-if="mail.view === 'calendar'">
        <div class="border-r border-line overflow-y-auto bg-sidebar text-sm">
          <CalendarSidebar />
        </div>
        <CalendarPane />
      </template>
      <SettingsPane v-else-if="mail.view === 'settings'" />
    </div>
  </div>

  <!-- Modals (outside layout flow) -->
  <ComposerModal v-if="mail.composer !== null" :prefill="mail.composer" @close="mail.closeComposer()" />
  <SourceViewer v-if="mail.sourceMail" />
  <ContactModal v-if="mail.contactModal" />
  <EventEditorModal />
  <DialogModal />
  <ToastContainer />
</template>
