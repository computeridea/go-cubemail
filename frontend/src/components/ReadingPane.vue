<script setup lang="ts">
/**
 * @component ReadingPane
 * @description The main email reading viewport. Shows the email header details
 * (subject, sender, recipients, dates), lists and links attachments, and renders
 * the email body inside a sandboxed iframe if HTML exists, falling back to clean
 * plain text with support for automatic signature sections.
 */

import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useMailStore } from '../stores/mail'
import { TAGS } from '../stores/mail/constants'
import { extIcon, extColor } from '../utils/helpers'
import { activeTheme, isThunderbirdTheme, roleValue } from '../utils/theme'
import Icon from './Icon.vue'
import SpinnerIcon from './SpinnerIcon.vue'
import EnvelopeIllustration from './EnvelopeIllustration.vue'

/**
 * Parses a calendar date string in DD/MM/YYYY or DD/MM/YYYY HH:MM format
 * (as produced by the Go backend iCalendar parser) into a JS Date.
 * Returns null for empty or unparseable input.
 *
 * @param s - The raw date/time string from calendarInfo.
 * @returns Date instance or null.
 */
function parseCalDate(s: string): Date | null {
  if (!s) return null
  let m = s.match(/^(\d{2})\/(\d{2})\/(\d{4}) (\d{2}):(\d{2})$/)
  if (m) return new Date(+m[3], +m[2] - 1, +m[1], +m[4], +m[5])
  m = s.match(/^(\d{2})\/(\d{2})\/(\d{4})$/)
  if (m) return new Date(+m[3], +m[2] - 1, +m[1])
  return null
}

/**
 * Formats a calendar event start/end pair into a human friendly string
 * e.g. "Monday, May 25, 2026 15:00 to 16:00".
 * Falls back to the raw start string if parsing fails.
 *
 * @param start - Formatted start date/time.
 * @param end - Optional formatted end date/time.
 * @returns Localized display string for the invitation bar.
 */
function formatCalDateTime(start: string, end: string): string {
  const d = parseCalDate(start)
  if (!d) return start
  const dayName = d.toLocaleDateString('it-IT', { weekday: 'long' })
  const date = d.toLocaleDateString('it-IT', { day: 'numeric', month: 'long', year: 'numeric' })
  const startTime = start.match(/(\d{2}:\d{2})$/)?.[1] ?? ''
  const endTime = end?.match(/(\d{2}:\d{2})$/)?.[1] ?? ''
  let result = `${dayName}, ${date}`
  if (startTime) {
    result += ` ${startTime}`
    if (endTime) result += ` – ${endTime}`
  }
  return result
}

/** Mail store instance containing selection and action API calls */
const mail = useMailStore()
/** Computed alias of the currently selected email message */
const m = computed(() => mail.selected)
/** True while the message body is being fetched from the backend */
const bodyLoading = computed(() => mail.bodyLoading)

/** Whether the "More" actions menu of the Thunderbird layout is open */
const moreOpen = ref(false)
/** Reference element of the "More" button and its menu */
const moreBtn = ref<HTMLElement | null>(null)

/** Closes the "More" menu when clicking outside its element */
function onDocClick(e: MouseEvent) {
  if (moreBtn.value && !moreBtn.value.contains(e.target as Node)) moreOpen.value = false
}

/** Registers the outside-click listener for the "More" menu */
onMounted(() => document.addEventListener('click', onDocClick))
/** Removes the outside-click listener */
onBeforeUnmount(() => document.removeEventListener('click', onDocClick))

/** Runs a Thunderbird "More" action and closes the menu */
function moreAction(fn: () => void) {
  moreOpen.value = false
  fn()
}

/**
 * Formats an ISO raw date string to a full localized display layout.
 *
 * @param raw - The raw date string.
 * @returns The formatted date/time string (e.g. "24/05/2026 19:57").
 */
function formatFullDate(raw) {
  if (!raw) return ''
  let d = new Date(raw)
  if (isNaN(d.getTime())) d = new Date(raw.replace(/^[A-Za-z]{3},\s*/, ''))
  if (isNaN(d.getTime())) d = new Date(raw.replace(' ', 'T'))
  if (isNaN(d.getTime())) return raw
  const dd = String(d.getDate()).padStart(2, '0')
  const mm = String(d.getMonth() + 1).padStart(2, '0')
  const hh = String(d.getHours()).padStart(2, '0')
  const min = String(d.getMinutes()).padStart(2, '0')
  return `${dd}/${mm}/${d.getFullYear()} ${hh}:${min}`
}

/**
 * Sandboxes the raw HTML body inside a standardized document block for
 * rendering secure and responsive content in the iframe.
 * The iframe does not inherit the page's roles, so the paper roles are written into it as resolved values and
 * recomputed when the theme changes.
 */
const srcdoc = computed(() => {
  const html = m.value?.htmlBody
  if (!html) return ''
  void activeTheme.value
  const paper = roleValue('--color-paper')
  const ink = roleValue('--color-on-paper')
  const link = roleValue('--color-paper-link')
  const font = roleValue('--font-paper')
  return `<!DOCTYPE html>
<html><head>
<meta charset="utf-8">
<style>
  html,body{margin:0;padding:12px 16px;font-family:${font};font-size:13.5px;color:${ink};line-height:1.6;background:${paper}}
  img{max-width:100%;height:auto}
  a{color:${link}}
  pre{white-space:pre-wrap;word-break:break-all}
  table{border-collapse:collapse}
</style>
</head><body>${html}</body></html>`
})
</script>

<template>
  <div class="relative bg-surface flex flex-col min-h-0">
    <!-- Empty state -->
    <div v-if="!m" class="flex-1 flex flex-col items-center justify-center bg-surface-2">
      <div class="es-root">
        <EnvelopeIllustration class="es-icon" />
        <p class="es-title">Seleziona un messaggio da leggere</p>
        <p class="es-sub">Nessun messaggio selezionato</p>
      </div>
    </div>

    <template v-else>
      <!-- Body loading overlay -->
      <div
        v-if="bodyLoading"
        class="absolute inset-0 z-20 flex flex-col items-center justify-center bg-surface/80 gap-3"
      >
        <SpinnerIcon />
        <span class="text-[12px] text-fg-subtle tracking-wide">Caricamento messaggio…</span>
      </div>

      <!-- Message header (Thunderbird layout) -->
      <div v-if="isThunderbirdTheme" class="tb-header px-4 py-2 border-b border-line bg-surface flex-shrink-0">
        <div class="flex items-start gap-2 flex-wrap">
          <div class="tb-avatar flex-shrink-0 mt-0.5">
            <Icon name="user" :size="13" />
          </div>
          <div class="flex-1 min-w-[200px] text-[12px] leading-snug">
            <div class="overflow-hidden whitespace-nowrap text-ellipsis">
              <b class="text-fg-strong">{{ m.from?.name }}</b>
              <span class="text-fg-subtle text-[11px] ml-1">&lt;{{ m.from?.addr }}&gt;</span>
            </div>
            <div class="flex items-baseline gap-2 text-[11px] text-fg-muted mt-0.5">
              <span class="flex-1 min-w-0 overflow-hidden whitespace-nowrap text-ellipsis">
                a <b class="text-fg">{{ m.to }}</b>
              </span>
              <span class="flex-shrink-0 whitespace-nowrap">{{ formatFullDate(m.rawDate || m.fullDate) }}</span>
            </div>
          </div>
          <!-- Inline action toolbar, as in Thunderbird -->
          <div class="tb-actions flex items-center flex-shrink-0 relative ml-auto">
            <button class="tb-action tb-act-reply" type="button" title="Rispondi" @click="mail.reply()">
              <Icon name="reply" :size="12" /><span>Rispondi</span>
            </button>
            <button class="tb-action tb-act-replyall" type="button" title="Rispondi a tutti" @click="mail.replyAll()">
              <Icon name="reply-all" :size="12" /><span>Rispondi a tutti</span>
            </button>
            <button class="tb-action tb-act-forward" type="button" title="Inoltra" @click="mail.forward()">
              <Icon name="forward" :size="12" /><span>Inoltra</span>
            </button>
            <button class="tb-action tb-act-archive" type="button" title="Archivia" @click="mail.archiveMail()">
              <Icon name="archive" :size="12" /><span>Archivia</span>
            </button>
            <button class="tb-action tb-act-spam" type="button" title="Segna come spam" @click="mail.spamMail()">
              <Icon name="shield-alert" :size="12" /><span>Spam</span>
            </button>
            <button class="tb-action tb-action-danger tb-act-delete" type="button" title="Elimina" @click="mail.deleteMail()">
              <Icon name="trash-2" :size="12" /><span>Elimina</span>
            </button>
            <div class="relative" ref="moreBtn">
              <button class="tb-action tb-act-more" type="button" title="Altro" @click.stop="moreOpen = !moreOpen">
                <Icon name="ellipsis" :size="12" /><span>Altro</span>
              </button>
              <div v-if="moreOpen" class="tb-more-menu" @click.stop>
                <button type="button" @click="moreAction(() => mail.showSource())">
                  <Icon name="code-2" :size="13" /> Visualizza sorgente
                </button>
                <button type="button" @click="moreAction(() => mail.toggleRead())">
                  <Icon name="circle-dot" :size="13" /> Segna come letto / non letto
                </button>
                <button type="button" @click="moreAction(() => mail.toggleStar())">
                  <Icon name="star" :size="13" /> Speciale / non speciale
                </button>
                <button type="button" @click="moreAction(() => mail.fetchFolderMessages(mail.folder))">
                  <Icon name="refresh-cw" :size="13" /> Aggiorna cartella
                </button>
                <div class="tb-more-sep"></div>
                <button
                  v-for="t in TAGS"
                  :key="t.id"
                  type="button"
                  :class="['tb-more-tag', `tb-tag-dot-${t.key}`, { on: m.tags?.includes(t.id) }]"
                  :title="`Etichetta ${t.name} (tasto ${t.key})`"
                  @click="moreAction(() => mail.toggleTag(t.id))"
                >
                  <span class="tb-tag-dot"></span>
                  <span class="flex-1">{{ t.name }}</span>
                  <span class="tb-tag-key">{{ t.key }}</span>
                </button>
              </div>
            </div>
          </div>
        </div>
        <h1 class="m-0 mt-1.5 mb-0 text-[15px] text-heading font-bold tracking-tight leading-snug">
          {{ m.subject }}
        </h1>
      </div>

      <!-- Message header (default layout) -->
      <div v-else class="py-3.5 px-4 border-b border-line bg-surface flex-shrink-0">
        <h1 class="m-0 mb-2.5 text-[17px] text-heading font-bold tracking-tight leading-snug">
          {{ m.subject }}
        </h1>
        <div class="flex items-start gap-3">
          <!-- Sender avatar -->
          <div class="w-9 h-9 bg-accent text-on-accent grid place-items-center flex-shrink-0 mt-0.5">
            <Icon name="user" :size="34" />
          </div>
          <!-- From / To -->
          <div class="flex-1 min-w-0 text-[13px] leading-snug">
            <div>
              <b class="text-fg-strong">{{ m.from?.name }}</b>
              <span class="text-fg-subtle text-[12px] ml-1">&lt;{{ m.from?.addr }}&gt;</span>
            </div>
            <div class="text-[12px] text-fg-muted mt-0.5">a <b class="text-fg">{{ m.to }}</b></div>
          </div>
          <!-- Date + actions -->
          <div class="flex-shrink-0 text-right">
            <div class="text-[12px] text-fg-muted mb-1.5">
              {{ formatFullDate(m.rawDate || m.fullDate) }}
            </div>
            <div class="flex gap-1 justify-end flex-wrap">
              <button class="tbtn tbtn-sm" type="button" @click="mail.reply()">
                <Icon name="reply" :size="12" /> Rispondi
              </button>
              <button class="tbtn tbtn-sm" type="button" @click="mail.replyAll()">
                <Icon name="reply-all" :size="12" /> Rispondi a tutti
              </button>
              <button class="tbtn tbtn-sm" type="button" @click="mail.forward()">
                <Icon name="forward" :size="12" /> Inoltra
              </button>
              <button class="tbtn tbtn-sm" type="button" title="Visualizza sorgente" @click="mail.showSource()">
                <Icon name="code-2" :size="12" />
              </button>
              <button class="tbtn tbtn-sm" type="button" title="Archivia" @click="mail.archiveMail()">
                <Icon name="archive" :size="12" />
              </button>
              <button class="tbtn tbtn-sm tbtn-danger" type="button" title="Elimina" @click="mail.deleteMail()">
                <Icon name="trash-2" :size="12" />
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Calendar invitation bar -->
      <div v-if="m.isCalendarRequest && m.calendarInfo" class="flex-shrink-0 border-b border-line bg-surface-2">
        <!-- Event summary row -->
        <div class="px-4 pt-3 pb-2 flex flex-wrap gap-x-5 gap-y-0.5 text-[12.5px] text-fg">
          <span v-if="m.calendarInfo.summary" class="font-semibold text-accent">
            {{ m.calendarInfo.summary }}
          </span>
          <span v-if="m.calendarInfo.start_time" class="text-fg-muted">
            {{ m.calendarInfo.start_time
            }}<template v-if="m.calendarInfo.end_time"> — {{ m.calendarInfo.end_time }}</template>
          </span>
          <span v-if="m.calendarInfo.location" class="text-fg-muted">
            <Icon name="map-pin" :size="11" class="inline mr-0.5" />{{ m.calendarInfo.location }}
          </span>
          <span v-if="m.calendarInfo.organizer" class="text-fg-subtle">
            Organizzatore: {{ m.calendarInfo.organizer }}
          </span>
        </div>
        <!-- Action buttons: RSVP for REQUEST, remove-only for CANCEL -->
        <div class="px-4 pb-3 flex flex-wrap gap-2">
          <template v-if="m.calendarInfo.method !== 'CANCEL'">
            <button
              class="px-3 py-1 text-[12px] font-semibold rounded-control bg-action text-on-action hover:bg-action-hover transition-colors"
              type="button"
              @click="mail.calendarRsvp('ACCEPTED')"
            >
              ACCETTA
            </button>
            <button
              class="px-3 py-1 text-[12px] font-semibold rounded-control bg-danger text-on-danger hover:opacity-90 transition-colors"
              type="button"
              @click="mail.calendarRsvp('DECLINED')"
            >
              RIFIUTA
            </button>
            <button
              class="px-3 py-1 text-[12px] font-semibold rounded-control border border-action-2-line bg-action-2 text-on-action-2 hover:bg-action-2-hover transition-colors"
              type="button"
              @click="mail.calendarRsvp('TENTATIVE')"
            >
              FORSE
            </button>
            <button
              class="px-3 py-1 text-[12px] font-semibold rounded-control border border-action-2-line bg-action-2 text-on-action-2 hover:bg-action-2-hover transition-colors"
              type="button"
              @click="mail.calendarDelegate()"
            >
              DELEGA ...
            </button>
            <button
              class="px-3 py-1 text-[12px] font-semibold rounded-control border border-action-2-line bg-action-2 text-on-action-2 hover:bg-action-2-hover transition-colors"
              type="button"
              @click="mail.calendarAddToCalendar()"
            >
              AGGIUNGI AL CALENDARIO
            </button>
          </template>
          <template v-else>
            <button
              class="px-3 py-1 text-[12px] font-semibold rounded-control border border-action-2-line bg-action-2 text-on-action-2 hover:bg-action-2-hover transition-colors"
              type="button"
              @click="mail.calendarAddToCalendar()"
            >
              RIMUOVI DAL CALENDARIO
            </button>
          </template>
        </div>
      </div>

      <!-- Attachments bar -->
      <div
        v-if="m.attachments?.length"
        class="flex flex-wrap gap-1.5 px-4 py-2 bg-surface-2 border-b border-line-soft flex-shrink-0"
      >
        <span
          class="text-[10.5px] uppercase text-fg-subtle tracking-wider font-semibold self-center mr-1 flex items-center gap-1"
        >
          <Icon name="paperclip" :size="11" />
          {{ m.attachments.length }} {{ m.attachments.length > 1 ? 'allegati' : 'allegato' }}
        </span>
        <a
          v-for="(a, i) in m.attachments"
          :key="i"
          :href="`/api/v1/mail/${m.folder}/${m.id}/attachment/${a.part ?? i}`"
          target="_blank"
          class="inline-flex items-center gap-1 px-1.5 py-0.5 bg-surface border border-line text-[11px] text-fg no-underline hover:border-action-2-hover-line hover:bg-accent-soft"
        >
          <Icon :name="extIcon(a.ext)" :size="11" :class="extColor(a.ext)" />
          <span class="font-medium max-w-[110px] overflow-hidden text-ellipsis whitespace-nowrap">{{ a.name }}</span>
          <span v-if="a.size" class="text-fg-subtle text-[10px]">· {{ a.size }}</span>
          <Icon name="download" :size="10" class="text-link" />
        </a>
      </div>

      <!-- Body: HTML in sandboxed iframe -->
      <iframe
        v-if="m.htmlBody"
        :srcdoc="srcdoc"
        sandbox="allow-popups allow-popups-to-escape-sandbox allow-same-origin"
        class="flex-1 w-full border-none"
        title="Contenuto del messaggio"
      ></iframe>

      <!-- Body: cancellation detail card -->
      <div
        v-else-if="m.isCalendarRequest && m.calendarInfo?.method === 'CANCEL' && !m.body?.length"
        class="flex-1 overflow-auto scroll-y py-5 px-5 text-[13px] text-fg"
      >
        <p class="mb-5 text-[13.5px]">Il tuo invito o l'intero evento è stato annullato.</p>

        <div v-if="m.calendarInfo.start_time" class="mb-4">
          <div class="text-[10.5px] uppercase tracking-wider text-fg-subtle font-semibold mb-0.5">Ora</div>
          <div>{{ formatCalDateTime(m.calendarInfo.start_time, m.calendarInfo.end_time) }}</div>
        </div>

        <div v-if="m.calendarInfo.location" class="mb-4">
          <div class="text-[10.5px] uppercase tracking-wider text-fg-subtle font-semibold mb-0.5">Luogo</div>
          <div>{{ m.calendarInfo.location }}</div>
        </div>

        <div v-if="m.calendarInfo.attendees?.length">
          <div class="text-[10.5px] uppercase tracking-wider text-fg-subtle font-semibold mb-1.5">Partecipanti</div>
          <div class="flex flex-wrap gap-1.5">
            <span
              v-for="a in m.calendarInfo.attendees"
              :key="a"
              class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-control bg-surface-2 border border-line-soft text-[11.5px] text-fg"
            >
              <Icon name="user" :size="12" class="text-fg-subtle" />{{ a }}
            </span>
          </div>
        </div>
      </div>

      <!-- Body: plain text fallback -->
      <div v-else class="flex-1 overflow-auto scroll-y py-4 px-5 text-[13.5px] leading-relaxed text-fg">
        <p v-if="!m.body?.length" class="text-fg-subtle text-[12px]">(messaggio vuoto)</p>
        <p v-for="(p, i) in m.body" :key="i" class="m-0 mb-3 last:mb-0">{{ p }}</p>
        <div
          v-if="m.signature"
          class="mt-5 pt-3 border-t border-dashed border-line text-[12px] text-fg-muted leading-snug"
        >
          <b class="text-fg">{{ m.signature.name }}</b><br />{{ m.signature.role }}
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.es-root {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
  animation: es-appear 0.45s ease-out both;
}
.es-icon {
  animation: es-float 3.2s ease-in-out infinite;
}
.es-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-fg);
  letter-spacing: -0.2px;
}
.es-sub {
  margin: 4px 0 0;
  font-size: 12.5px;
  color: var(--color-fg-subtle);
}
@keyframes es-float {
  0%,
  100% {
    transform: translateY(0px);
  }
  50% {
    transform: translateY(-7px);
  }
}
@keyframes es-appear {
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
