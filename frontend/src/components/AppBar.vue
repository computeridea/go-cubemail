<script setup lang="ts">
/**
 * @component AppBar
 * @description The application's top navigation bar. Displays the brand,
 * tabs for view navigation (Mail, Contacts, Calendar), global search bar,
 * active user email, and logout controls.
 * In the Thunderbird themes it becomes the Thunderbird tab strip: the blue
 * "New Message" button on the left, the view tabs, then the global search and
 * the account on the right.
 */

import { useAuthStore } from '../stores/auth'
import { useMailStore } from '../stores/mail'
import { isThunderbirdTheme } from '../utils/theme'
import BrandMark from './BrandMark.vue'
import Icon from './Icon.vue'

/** Authentication store instance */
const auth = useAuthStore()
/** Mail and UI navigation store instance */
const mail = useMailStore()

/** Navigation tabs metadata */
const TABS = [
  { id: 'mail', label: 'Posta', icon: 'mail' },
  { id: 'contacts', label: 'Contatti', icon: 'users' },
  { id: 'calendar', label: 'Calendario', icon: 'calendar' },
  { id: 'settings', label: 'Impostazioni', icon: 'settings' },
]
</script>

<template>
  <!-- Thunderbird layout -->
  <div
    v-if="isThunderbirdTheme"
    class="tb-appbar on-header flex items-stretch bg-header text-on-header border-b border-header-line select-none flex-shrink-0"
  >
    <div class="flex items-center pl-2 pr-2 flex-shrink-0">
      <button class="tb-newmsg tbtn tbtn-primary" type="button" @click="mail.compose()">
        <Icon name="pencil-line" :size="14" /> Nuovo messaggio
      </button>
    </div>

    <nav class="flex items-stretch tb-tabs">
      <button
        v-for="tab in TABS"
        :key="tab.id"
        type="button"
        :class="['tb-tab flex items-center gap-1.5 px-3 text-[12.5px] cursor-pointer', mail.view === tab.id ? 'tab-on' : '']"
        @click="mail.view = tab.id"
      >
        <Icon :name="tab.icon" :size="14" />
        <span>{{ tab.label }}</span>
      </button>
    </nav>

    <div class="flex-1 flex items-center justify-end px-3 gap-2">
      <form class="tb-global-search search-box" @submit.prevent>
        <input
          type="text"
          placeholder="Cerca…"
          :value="mail.query"
          @input="mail.query = ($event.target as HTMLInputElement).value"
        />
        <button v-if="mail.query" type="button" class="tb-search-clear" title="Cancella" @click="mail.query = ''">
          <Icon name="x" :size="12" />
        </button>
      </form>
    </div>

    <div class="flex items-center gap-2.5 px-3 border-l border-header-line flex-shrink-0">
      <span class="text-on-header text-[12px]">{{ auth.currentUser.email }}</span>
      <button
        type="button"
        class="inline-flex items-center justify-center w-7 h-[24px] bg-transparent border border-header-control-line text-on-header-muted hover:bg-header-hover hover:text-on-header rounded-control cursor-pointer"
        title="Esci"
        @click="auth.handleLogout()"
      >
        <Icon name="log-out" :size="14" />
      </button>
    </div>
  </div>

  <!-- Default layout -->
  <div
    v-else
    class="on-header h-11 flex items-stretch bg-header text-on-header border-b border-header-line select-none flex-shrink-0"
  >
    <!-- Brand -->
    <div
      class="flex items-center gap-2.5 px-4 font-bold text-[14px] tracking-[0.3px] bg-header-brand border-r border-header-line min-w-[220px]"
    >
      <BrandMark :size="26" />
      <div><b>Web</b>mail</div>
    </div>

    <!-- Navigation tabs -->
    <nav class="flex items-stretch">
      <button
        v-for="tab in TABS"
        :key="tab.id"
        type="button"
        :class="[
          'flex items-center gap-1.5 px-4 text-[12.5px] cursor-pointer border-r border-header-line',
          mail.view === tab.id
            ? 'tab-on'
            : 'bg-transparent text-on-header-muted hover:bg-header-hover hover:text-on-header',
        ]"
        @click="mail.view = tab.id"
      >
        <Icon :name="tab.icon" :size="14" />
        <span>{{ tab.label }}</span>
      </button>
    </nav>

    <!-- Search -->
    <div class="flex-1 flex items-center px-3">
      <form class="search-box w-full" @submit.prevent>
        <select>
          <option>Tutte le cartelle</option>
          <option>Posta in arrivo</option>
          <option>Posta inviata</option>
          <option>Da…</option>
          <option>Oggetto…</option>
        </select>
        <input
          type="text"
          placeholder="Cerca nella posta (mittente, oggetto, corpo, nome allegato…)"
          :value="mail.query"
          @input="mail.query = ($event.target as HTMLInputElement).value"
        />
        <button type="submit">Cerca</button>
      </form>
    </div>

    <!-- User + Logout -->
    <div class="flex items-center gap-2.5 px-4 border-l border-header-line">
      <span class="text-on-header text-[12.5px]">{{ auth.currentUser.email }}</span>
      <button
        type="button"
        class="inline-flex items-center justify-center w-7 h-[26px] bg-transparent border border-header-control-line text-on-header-muted hover:bg-header-hover hover:text-on-header hover:border-tab-mark rounded-control cursor-pointer"
        title="Esci"
        @click="auth.handleLogout()"
      >
        <Icon name="log-out" :size="14" />
      </button>
    </div>
  </div>
</template>
