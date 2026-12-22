<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import Icon from './Icon.vue'
import { useMailStore } from '../stores/mail'
import type { CalendarEvent } from '../types'

const mail = useMailStore()

const form = ref({
  summary: '',
  description: '',
  location: '',
  start_at: '',
  end_at: '',
  is_all_day: false,
  calendar_id: 0,
  rrule: '',
  organizer_name: '',
  organizer_email: '',
})

const saving = ref(false)

function toLocalInput(iso: string): string {
  if (!iso) return ''
  const d = new Date(iso)
  if (isNaN(d.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function fromLocalInput(val: string): string {
  if (!val) return ''
  return new Date(val).toISOString()
}

watch(
  () => mail.selectedEvent,
  (ev) => {
    if (!ev) return
    const defaultCal = mail.calendars.find((c) => c.is_default) ?? mail.calendars[0]
    form.value = {
      summary: ev.summary ?? '',
      description: ev.description ?? '',
      location: ev.location ?? '',
      start_at: toLocalInput(ev.start_at),
      end_at: toLocalInput(ev.end_at),
      is_all_day: ev.is_all_day ?? false,
      calendar_id: ev.calendar_id || defaultCal?.id || 0,
      rrule: ev.rrule ?? '',
      organizer_name: ev.organizer_name ?? '',
      organizer_email: ev.organizer_email ?? '',
    }
  },
  { immediate: true },
)

const isNew = computed(() => !mail.selectedEvent?.id)
const title = computed(() => (isNew.value ? 'Nuovo evento' : 'Modifica evento'))

async function save() {
  if (!form.value.summary.trim()) return
  saving.value = true
  try {
    const payload: Partial<CalendarEvent> = {
      calendar_id: form.value.calendar_id,
      summary: form.value.summary.trim(),
      description: form.value.description,
      location: form.value.location,
      start_at: fromLocalInput(form.value.start_at),
      end_at: fromLocalInput(form.value.end_at),
      is_all_day: form.value.is_all_day,
      rrule: form.value.rrule || undefined,
      organizer_name: form.value.organizer_name || undefined,
      organizer_email: form.value.organizer_email || undefined,
    }
    if (isNew.value) {
      await mail.createEvent(payload)
    } else {
      await mail.updateEvent(mail.selectedEvent!.id, payload)
    }
    await mail.fetchEvents()
    mail.closeEditor()
  } catch {
    // toast shown by action
  } finally {
    saving.value = false
  }
}

async function remove() {
  if (!mail.selectedEvent?.id) return
  if (!confirm('Eliminare questo evento?')) return
  await mail.deleteEvent(mail.selectedEvent.id)
  mail.closeEditor()
}
</script>

<template>
  <div
    v-if="mail.editorOpen"
    class="fixed inset-0 z-50 flex items-center justify-center"
    @click.self="mail.closeEditor()"
  >
    <div class="absolute inset-0 bg-overlay" />
    <div class="relative bg-surface rounded-surface sh-dialog w-full max-w-lg mx-4 z-10 flex flex-col">
      <!-- Header -->
      <div class="flex items-center justify-between px-5 py-3.5 border-b border-line">
        <span class="font-semibold text-fg">{{ title }}</span>
        <button class="tbtn p-1" @click="mail.closeEditor()">
          <Icon name="x" :size="14" />
        </button>
      </div>

      <!-- Body -->
      <div class="overflow-y-auto px-5 py-4 space-y-3">
        <!-- Title -->
        <div>
          <label class="block text-xs text-fg-muted mb-1">Titolo *</label>
          <input
            v-model="form.summary"
            class="w-full border border-line rounded-control px-2.5 py-1.5 text-sm"
            placeholder="Titolo evento"
            autofocus
          />
        </div>

        <!-- Calendar -->
        <div>
          <label class="block text-xs text-fg-muted mb-1">Calendario</label>
          <select v-model="form.calendar_id" class="w-full border border-line rounded-control px-2.5 py-1.5 text-sm">
            <option v-for="cal in mail.calendars" :key="cal.id" :value="cal.id">{{ cal.name }}</option>
          </select>
        </div>

        <!-- All day -->
        <label class="flex items-center gap-2 text-sm cursor-pointer">
          <input type="checkbox" v-model="form.is_all_day" class="checkbox" />
          Tutto il giorno
        </label>

        <!-- Start / End -->
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs text-fg-muted mb-1">Inizio</label>
            <input
              v-model="form.start_at"
              :type="form.is_all_day ? 'date' : 'datetime-local'"
              class="w-full border border-line rounded-control px-2.5 py-1.5 text-sm"
            />
          </div>
          <div>
            <label class="block text-xs text-fg-muted mb-1">Fine</label>
            <input
              v-model="form.end_at"
              :type="form.is_all_day ? 'date' : 'datetime-local'"
              class="w-full border border-line rounded-control px-2.5 py-1.5 text-sm"
            />
          </div>
        </div>

        <!-- Location -->
        <div>
          <label class="block text-xs text-fg-muted mb-1">Luogo</label>
          <input
            v-model="form.location"
            class="w-full border border-line rounded-control px-2.5 py-1.5 text-sm"
            placeholder="Luogo (facoltativo)"
          />
        </div>

        <!-- Description -->
        <div>
          <label class="block text-xs text-fg-muted mb-1">Descrizione</label>
          <textarea
            v-model="form.description"
            rows="3"
            class="w-full border border-line rounded-control px-2.5 py-1.5 text-sm resize-none"
            placeholder="Note (facoltative)"
          />
        </div>

        <!-- Recurrence -->
        <div>
          <label class="block text-xs text-fg-muted mb-1">Ricorrenza (RRULE)</label>
          <select v-model="form.rrule" class="w-full border border-line rounded-control px-2.5 py-1.5 text-sm">
            <option value="">Nessuna ricorrenza</option>
            <option value="FREQ=DAILY">Giornaliera</option>
            <option value="FREQ=WEEKLY">Settimanale</option>
            <option value="FREQ=MONTHLY">Mensile</option>
            <option value="FREQ=YEARLY">Annuale</option>
            <option value="FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR">Giorni feriali (lun–ven)</option>
          </select>
        </div>
      </div>

      <!-- Footer -->
      <div class="flex items-center justify-between px-5 py-3 border-t border-line">
        <button v-if="!isNew" class="tbtn tbtn-danger hover:bg-err-soft" @click="remove">
          <Icon name="trash-2" :size="13" class="mr-1" /> Elimina
        </button>
        <div v-else />
        <div class="flex gap-2">
          <button class="tbtn" @click="mail.closeEditor()">Annulla</button>
          <button class="tbtn tbtn-primary" :disabled="saving || !form.summary.trim()" @click="save">
            <Icon v-if="saving" name="loader-circle" :size="13" class="animate-spin mr-1" />
            {{ isNew ? 'Crea' : 'Salva' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
