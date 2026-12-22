<script setup lang="ts">
/**
 * @component MailList
 * @description The middle column mail list panel. Renders the list of emails
 * in the active folder, supports single and batch checkbox selections, lists attachments/stars
 * indicators, handles row clicks to open emails, and implements empty state messages.
 * In the Thunderbird themes it also renders the Thunderbird header, the quick filter
 * bar, the column headers and one-line message rows.
 */

import { useMailStore } from '../stores/mail'
import { formatDate, formatTbDate, folderLabelIt } from '../utils/helpers'
import { isThunderbirdTheme } from '../utils/theme'
import type { MailMessage } from '../types'
import Icon from './Icon.vue'

/** Mail store instance containing visible mails and selection state */
const mail = useMailStore()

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
          type="text"
          placeholder="Cerca…"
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
      <button type="button" class="tb-qf-btn" disabled title="Le etichette non sono disponibili">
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

    <!-- Column headers -->
    <div class="tb-cols flex items-center px-2 text-[11px] text-fg-muted border-b border-line flex-shrink-0">
      <span class="w-[32px]"></span>
      <span class="flex-[0_0_150px]">Corrispondenti</span>
      <span class="flex-1">Oggetto</span>
      <span class="flex-[0_0_108px] text-right">Data</span>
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
        :class="['mail-row tb-row', { unread: m.unread, selected: m.id === mail.selectedId }]"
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
