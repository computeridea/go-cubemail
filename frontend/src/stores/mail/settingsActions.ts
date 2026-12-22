import axios from 'axios'
import type { Ref } from 'vue'
import type { Identity, UserSettings } from '../../types'
import type { useAuthStore } from '../auth'
import type { useToastStore } from '../toast'
import { applyTagColors } from '../../utils/tagColors'

type AuthStore = ReturnType<typeof useAuthStore>
type ToastStore = ReturnType<typeof useToastStore>

interface SettingsActionsContext {
  auth: AuthStore
  toast: ToastStore
  identities: Ref<Identity[]>
  settings: Ref<UserSettings | null>
}

const DEFAULT_SETTINGS: UserSettings = {
  rows_per_page: 50,
  timezone: 'UTC',
  compose_html: true,
  date_format: '02/01/2006 15:04',
  signature_pos: 'below',
  oof_enabled: false,
  oof_message: '',
  theme: '',
  tag_colors: {},
  keep_unread_on_open: false,
}

export function useSettingsActions({ auth, toast, identities, settings }: SettingsActionsContext) {
  async function fetchSettings(): Promise<void> {
    if (!auth.isApiOnline) return
    try {
      const res = await axios.get(`${API_BASE}/settings`)
      settings.value = res.data as UserSettings
      // the user's own theme replaces the one this browser remembered
      auth.setTheme(settings.value.theme || '')
      applyTagColors(settings.value.tag_colors)
    } catch {
      settings.value = { ...DEFAULT_SETTINGS }
    }
  }

  async function saveSettings(data: Partial<UserSettings>): Promise<void> {
    try {
      const res = await axios.put(`${API_BASE}/settings`, data)
      settings.value = res.data as UserSettings
      applyTagColors(settings.value.tag_colors)
      toast.success('Impostazioni salvate.')
    } catch (e: any) {
      toast.error(e.response?.data?.error || 'Salvataggio impostazioni non riuscito.')
    }
  }

  /**
   * Saves the theme choice ('' follows the server default) and reports whether the server accepted it, so the
   * caller can put the previous theme back. Unlike saveSettings it shows no toast.
   */
  async function saveTheme(id: string): Promise<boolean> {
    try {
      const res = await axios.put(`${API_BASE}/settings`, { theme: id })
      settings.value = res.data as UserSettings
      return true
    } catch {
      return false
    }
  }

  /**
   * Saves the custom colors of labels 1-5 and applies them. An empty object restores the theme defaults.
   * Reports whether the server accepted the colors, so the caller can put the previous ones back.
   */
  async function saveTagColors(colors: Record<string, string>): Promise<boolean> {
    try {
      const res = await axios.put(`${API_BASE}/settings`, { tag_colors: colors })
      settings.value = res.data as UserSettings
      applyTagColors(settings.value.tag_colors)
      toast.success('Colori delle etichette salvati.')
      return true
    } catch (e: any) {
      toast.error(e.response?.data?.error || 'Salvataggio colori non riuscito.')
      return false
    }
  }

  async function fetchIdentities(): Promise<void> {
    if (!auth.isApiOnline) return
    try {
      const res = await axios.get(`${API_BASE}/identities`)
      identities.value = (res.data.identities ?? []) as Identity[]
    } catch {}
  }

  async function createIdentity(data: Omit<Identity, 'id'>): Promise<void> {
    try {
      const res = await axios.post(`${API_BASE}/identities`, data)
      identities.value = [...identities.value, res.data as Identity]
      toast.success('Identità creata.')
    } catch (e: any) {
      toast.error(e.response?.data?.error || 'Creazione identità non riuscita.')
      throw e
    }
  }

  async function updateIdentity(id: number, data: Omit<Identity, 'id'>): Promise<void> {
    try {
      const res = await axios.put(`${API_BASE}/identities/${id}`, data)
      const updated = res.data as Identity
      identities.value = identities.value.map((i) => (i.id === id ? updated : i))
      toast.success('Identità aggiornata.')
    } catch (e: any) {
      toast.error(e.response?.data?.error || 'Aggiornamento identità non riuscito.')
      throw e
    }
  }

  async function deleteIdentity(id: number): Promise<void> {
    try {
      await axios.delete(`${API_BASE}/identities/${id}`)
      identities.value = identities.value.filter((i) => i.id !== id)
      toast.success('Identità eliminata.')
    } catch (e: any) {
      toast.error(e.response?.data?.error || 'Eliminazione identità non riuscita.')
    }
  }

  async function setDefaultIdentity(id: number): Promise<void> {
    try {
      await axios.post(`${API_BASE}/identities/${id}/default`)
      identities.value = identities.value.map((i) => ({ ...i, is_default: i.id === id }))
    } catch {}
  }

  const defaultIdentity = () => identities.value.find((i) => i.is_default) ?? identities.value[0] ?? null

  return {
    fetchSettings,
    saveSettings,
    saveTheme,
    saveTagColors,
    fetchIdentities,
    createIdentity,
    updateIdentity,
    deleteIdentity,
    setDefaultIdentity,
    defaultIdentity,
  }
}
