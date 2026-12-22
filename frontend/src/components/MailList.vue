<script setup lang="ts">
/**
 * @component MailList
 * @description The middle column mail list panel. Renders the list of emails
 * in the active folder, supports single and batch checkbox selections, lists attachments/stars
 * indicators, handles row clicks to open emails, and implements empty state messages.
 * In the Thunderbird themes it also renders the Thunderbird header, the quick filter
 * bar, the column headers and one-line message rows.
 */

import { computed, nextTick, ref, watch } from 'vue'
import { useMailStore } from '../stores/mail'
import { TAGS } from '../stores/mail/constants'
import { formatDate, formatTbDate, folderLabelIt } from '../utils/helpers'
import { isThunderbirdTheme } from '../utils/theme'
import type { MailMessage } from '../types'
import Icon from './Icon.vue'

/** Mail store instance containing visible mails and selection state */
const mail = useMailStore()

/** Resizable columns of the Thunderbird list (widths in px, saved in localStorage) */
const COL_FROM_KEY = 'cubemail.tb.colFrom'
const COL_DATE_KEY = 'cubemail.tb.colDate'
const FROM_MIN = 80
const FROM_MAX = 420
const DATE_MIN = 60
const DATE_MAX = 240

/** Clamps a column width between the given limits */
function clamp(v: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, Math.round(v)))
}

/** Reads a saved column width, or returns the fallback */
function readWidth(key: string, fallback: number, min: number, max: number): number {
  try {
    const raw = Number(localStorage.getItem(key))
    return Number.isFinite(raw) && raw > 0 ? clamp(raw, min, max) : fallback
  } catch {
    return fallback
  }
}

const colFrom = ref(readWidth(COL_FROM_KEY, 150, FROM_MIN, FROM_MAX))
const colDate = ref(readWidth(COL_DATE_KEY, 108, DATE_MIN, DATE_MAX))
/** Grid template shared by the header and the rows, so columns stay aligned while resizing */
const gridCols = computed(() => `32px ${colFrom.value}px minmax(180px, 1fr) ${colDate.value}px`)

/** Handler that will be attached to the window while a column resize is in progress */
let stopResize: (() => void) | null = null

/**
 * Starts a drag resize of a column. `from` uses the right edge of the column,
 * `date` the left edge (drag left to widen the date column).
 */
function startResize(which: 'from' | 'date', e: PointerEvent): void {
  e.preventDefault()
  e.stopPropagation()
  stopResize?.()
  const startX = e.clientX
  const start = which === 'from' ? colFrom.value : colDate.value
  const move = (ev: PointerEvent) => {
    const dx = ev.clientX - startX
    if (which === 'from') colFrom.value = clamp(start + dx, FROM_MIN, FROM_MAX)
    else colDate.value = clamp(start - dx, DATE_MIN, DATE_MAX)
  }
  const up = () => {
    stopResize?.()
  }
  stopResize = () => {
    window.removeEventListener('pointermove', move)
    window.removeEventListener('pointerup', up)
    document.body.style.cursor = ''
    stopResize = null
    try {
      localStorage.setItem(COL_FROM_KEY, String(colFrom.value))
      localStorage.setItem(COL_DATE_KEY, String(colDate.value))
    } catch {
      /* storage not available: keep widths for this session only */
    }
  }
  document.body.style.cursor = 'col-resize'
  window.addEventListener('pointermove', move)
  window.addEventListener('pointerup', up)
}

/** Reference of the quick filter field, focused by the Ctrl+Shift+K shortcut */
const filterInput = ref<HTMLInputElement | null>(null)
watch(
  () => mail.focusFilterSeq,
  async () => {
    await nextTick()
    filterInput.value?.focus()
    filterInput.value?.select()
  },
)

/** CSS class of the first tag of a message: Thunderbird colors the row text with the tag color */
function tagClass(m: MailMessage): string {
  const first = TAGS.find((t) => m.tags?.includes(t.id))
  return first ? `tb-tag-${first.key}` : ''
}

/** Names of the tags of a message, for the row tooltip */
function tagsTitle(m: MailMessage): string {
  const names = TAGS.filter((t) => m.tags?.includes(t.id)).map((t) => t.name)
  return names.length ? `Etichette: ${names.join(', ')}` : ''
}

/** Toggles of the second Thunderbird filter row: the field searched by the filter text */
const filterFields = [
  { id: 'from', label: 'Mittente' },
  { id: 'to', label: 'Destinatari' },
  { id: 'subject', label: 'Oggetto' },
  { id: 'body', label: 'Corpo' },
] as const

/** Formats a count with the locale thousand separator (135972 -> 135.972) */
function formatCount(n: number): string {
  return n.toLocaleString('it-IT')
}

/** Message count label in Italian ("1 messaggio", "135.972 messaggi") */
function messagesLabel(n: number): string {
  return n === 1 ? '1 messaggio' : `${formatCount(n)} messaggi`
}

/**
 * Handles the drag start event for message rows.
 * Serializes the dragged message ID, or the complete set of selected message UIDs
 * if the dragged message is part of the batch selection.
 *
 * @param event - The HTML5 drag event.
 * @param message - The mail message row being dragged.
 */
function onDragStart(event: DragEvent, message: MailMessage) {
  let idsToMove = [message.id]
  if (mail.selectedIds.has(message.id)) {
    idsToMove = Array.from(mail.selectedIds)
  }
  event.dataTransfer?.setData('text/plain', JSON.stringify(idsToMove))
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move'
  }
}
</script>

<template>
  <!-- Thunderbird layout -->
  <div v-if="isThunderbirdTheme" class="tb-mail-list bg-surface flex flex-col min-h-0">
    <!-- Folder title and message total -->
    <div class="tb-list-title flex items-baseline gap-2 px-3 pt-2 pb-1 flex-shrink-0">
      <h2 class="m-0 text-[14px] text-heading font-bold tracking-tight">{{ folderLabelIt(mail.currentFolderLabel) }}</h2>
      <span class="text-[11.5px] text-fg-muted">{{ messagesLabel(mail.currentFolderTotal) }}</span>
      <span class="flex-1"></span>
      <div class="inline-flex items-center gap-1 text-[11px] text-fg-muted">
        <select
          v-model="mail.sortBy"
          class="tb-sort rounded-control bg-transparent border-0 text-[11px] text-fg-muted cursor-pointer outline-none"
          title="Ordina per"
        >
          <option value="date">Data</option>
          <option value="from">Da</option>
          <option value="subject">Oggetto</option>
          <option value="size">Dimensione</option>
        </select>
        <button
          class="h-[18px] w-[18px] flex items-center justify-center bg-transparent border-0 text-fg-muted cursor-pointer"
          :title="mail.sortDir === 'asc' ? 'Crescente' : 'Decrescente'"
          @click="mail.sortDir = mail.sortDir === 'asc' ? 'desc' : 'asc'"
        >
          <Icon :name="mail.sortDir === 'asc' ? 'arrow-up' : 'arrow-down'" :size="11" />
        </button>
      </div>
    </div>

    <!-- Quick filter bar -->
    <div class="tb-quickfilter flex items-center gap-1.5 px-2 pb-1.5 flex-shrink-0">
      <div class="tb-filter-input">
        <Icon name="search" :size="13" class="tb-filter-lens" />
        <input
          ref="filterInput"
          type="text"
          placeholder="Filtra messaggi…"
          title="Filtra i messaggi (Ctrl+Maiusc+K)"
          :value="mail.query"
          @input="mail.query = ($event.target as HTMLInputElement).value"
        />
        <button v-if="mail.query" type="button" title="Cancella" @click="mail.query = ''">
          <Icon name="x" :size="11" />
        </button>
      </div>
      <button
        type="button"
        :class="['tb-qf-btn', { on: mail.quickFilter.unread }]"
        title="Mostra solo i messaggi non letti"
        @click="mail.quickFilter.unread = !mail.quickFilter.unread"
      >
        <Icon name="circle-dot" :size="13" /><span>Non letti</span>
      </button>
      <button
        type="button"
        :class="['tb-qf-btn', { on: mail.quickFilter.starred }]"
        title="Mostra solo i messaggi speciali"
        @click="mail.quickFilter.starred = !mail.quickFilter.starred"
      >
        <Icon name="star" :size="13" /><span>Speciali</span>
      </button>
      <button
        type="button"
        :class="['tb-qf-btn', { on: mail.quickFilter.contacts }]"
        title="Mostra solo i messaggi provenienti dalla rubrica"
        @click="mail.quickFilter.contacts = !mail.quickFilter.contacts"
      >
        <Icon name="users" :size="13" /><span>In rubrica</span>
      </button>
      <button
        type="button"
        :class="['tb-qf-btn', { on: mail.quickFilter.tags }]"
        title="Mostra solo i messaggi con etichette"
        @click="mail.quickFilter.tags = !mail.quickFilter.tags"
      >
        <Icon name="tag" :size="13" /><span>Etichette</span>
      </button>
      <button
        type="button"
        :class="['tb-qf-btn', { on: mail.quickFilter.attachments }]"
        title="Mostra solo i messaggi con allegati"
        @click="mail.quickFilter.attachments = !mail.quickFilter.attachments"
      >
        <Icon name="paperclip" :size="13" /><span>Allegati</span>
      </button>
      <span class="ml-auto text-[11px] text-fg-muted whitespace-nowrap">{{ messagesLabel(mail.visibleMails.length) }}</span>
    </div>

    <!-- Filter messages by row -->
    <div class="tb-filter-fields flex items-center gap-1 px-2 pb-1.5 flex-shrink-0">
      <span class="text-[11px] text-fg-muted mr-0.5 whitespace-nowrap">Filtra i messaggi per:</span>
      <button
        v-for="f in filterFields"
        :key="f.id"
        type="button"
        :class="['tb-qf-btn', { on: mail.filterField === f.id }]"
        :title="`Filtra i messaggi per ${f.label.toLowerCase()}`"
        @click="mail.filterField = mail.filterField === f.id ? 'all' : f.id"
      >
        <span>{{ f.label }}</span>
      </button>
    </div>

    <!-- Column headers (resizable by dragging the edges, as in Thunderbird) -->
    <div
      class="tb-cols text-[11px] text-fg-muted border-b border-line flex-shrink-0"
      :style="{ gridTemplateColumns: gridCols }"
    >
      <span></span>
      <span class="tb-col">
        Corrispondenti
        <button
          type="button"
          class="tb-col-resize tb-col-resize-end"
          title="Trascina per ridimensionare la colonna"
          aria-label="Ridimensiona la colonna Corrispondenti"
          @pointerdown="startResize('from', $event)"
        ></button>
      </span>
      <span>Oggetto</span>
      <span class="tb-col">
        Data
        <button
          type="button"
          class="tb-col-resize tb-col-resize-start"
          title="Trascina per ridimensionare la colonna"
          aria-label="Ridimensiona la colonna Data"
          @pointerdown="startResize('date', $event)"
        ></button>
      </span>
    </div>

    <!-- Empty state -->
    <div
      v-if="mail.visibleMails.length === 0"
      class="flex-1 flex items-center justify-center text-fg-subtle text-[12px] px-5 py-10 text-center"
    >
      {{ mail.query ? `Nessun messaggio corrisponde a "${mail.query}"` : 'Questa cartella è vuota.' }}
    </div>

    <!-- Message rows -->
    <div v-else class="flex-1 overflow-auto scroll-y">
      <div
        v-for="m in mail.visibleMails"
        :key="m.id"
        :class="['mail-row tb-row', { unread: m.unread, selected: m.id === mail.selectedId }, tagClass(m)]"
        :style="{ gridTemplateColumns: gridCols }"
        :title="tagsTitle(m)"
        draggable="true"
        @dragstart="onDragStart($event, m)"
        @click="mail.selectMsg(m.id)"
      >
        <!-- Flags: unread dot, star, attachment -->
        <div class="tb-row-flags flex items-center gap-1">
          <Icon v-if="m.unread" name="circle" :size="8" class="tb-unread-dot" title="Non letto" />
          <Icon v-if="m.starred" name="star" :size="12" class="star" />
          <Icon v-if="m.attachments?.length" name="paperclip" :size="12" class="flag" />
        </div>

        <!-- Correspondent -->
        <div class="from tb-row-from overflow-hidden whitespace-nowrap text-ellipsis">
          {{ m.from?.name || m.from?.addr || '(sconosciuto)' }}
        </div>

        <!-- Subject -->
        <div class="subject tb-row-subject overflow-hidden whitespace-nowrap text-ellipsis">
          {{ m.subject }}
        </div>

        <!-- Date -->
        <div class="date tb-row-date tabular-nums text-right whitespace-nowrap">
          {{ formatTbDate(m.rawDate || m.date) }}
        </div>
      </div>
    </div>
  </div>

  <!-- Default layout -->
  <div v-else class="bg-surface border-r border-line flex flex-col min-h-0">
    <!-- Header -->
    <div class="strip h-10 px-3 bg-surface-2 border-b border-line flex items-center justify-between flex-shrink-0">
      <h2 class="m-0 text-[13px] text-heading font-bold tracking-tight">
        {{ mail.currentFolderLabel }}
      </h2>
      <div class="inline-flex items-center gap-1.5 text-[12px] text-fg-muted">
        <span class="text-[11.5px]">Ordina per</span>
        <select
          v-model="mail.sortBy"
          class="rounded-control bg-action-2 border border-action-2-line h-[22px] px-1.5 text-[11.5px] text-on-action-2 hover:bg-action-2-hover cursor-pointer outline-none"
        >
          <option value="date">Data</option>
          <option value="from">Da</option>
          <option value="subject">Oggetto</option>
          <option value="size">Dimensione</option>
        </select>
        <button
          class="h-[22px] w-[22px] flex items-center justify-center rounded-control border border-action-2-line bg-action-2 hover:bg-action-2-hover text-on-action-2 cursor-pointer outline-none"
          :title="mail.sortDir === 'asc' ? 'Crescente' : 'Decrescente'"
          @click="mail.sortDir = mail.sortDir === 'asc' ? 'desc' : 'asc'"
        >
          <Icon :name="mail.sortDir === 'asc' ? 'arrow-up' : 'arrow-down'" :size="11" />
        </button>
      </div>
    </div>

    <!-- Empty state -->
    <div
      v-if="mail.visibleMails.length === 0"
      class="flex-1 flex items-center justify-center text-fg-subtle text-[12px] px-5 py-10 text-center"
    >
      {{ mail.query ? `Nessun messaggio corrisponde a "${mail.query}"` : 'Questa cartella è vuota.' }}
    </div>

    <!-- Message rows -->
    <div v-else class="flex-1 overflow-auto scroll-y">
      <div
        v-for="m in mail.visibleMails"
        :key="m.id"
        :class="['mail-row', { unread: m.unread, selected: m.id === mail.selectedId }]"
        draggable="true"
        @dragstart="onDragStart($event, m)"
        @click="mail.selectMsg(m.id)"
      >
        <!-- Checkbox -->
        <div :class="['checkbox', { on: mail.selectedIds.has(m.id) }]" @click.stop="mail.toggleSelect(m.id)"></div>

        <!-- From / Subject / Snippet -->
        <div class="min-w-0" style="grid-column: 2; grid-row: 1/4">
          <div class="from text-[12.5px] overflow-hidden whitespace-nowrap text-ellipsis">
            {{ m.from?.name || m.from?.addr || '(sconosciuto)' }}
          </div>
          <div class="subject text-[12.5px] overflow-hidden whitespace-nowrap text-ellipsis mt-px">
            {{ m.subject }}
          </div>
          <div class="snippet text-[11.5px] overflow-hidden whitespace-nowrap text-ellipsis mt-0.5">
            {{ m.snippet }}
          </div>
        </div>

        <!-- Date -->
        <div class="date text-[11px] tabular-nums pt-0.5 text-right" style="grid-column: 3; grid-row: 1">
          {{ formatDate(m.rawDate || m.date) }}
        </div>

        <!-- Flags -->
        <div class="flex flex-col items-end gap-1 mt-0.5" style="grid-column: 3; grid-row: 2/4">
          <Icon v-if="m.starred" name="star" :size="12" class="star" />
          <Icon v-if="m.attachments?.length" name="paperclip" :size="12" class="flag" />
        </div>
      </div>
    </div>
  </div>
</template>
