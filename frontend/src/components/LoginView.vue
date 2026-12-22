<script setup lang="ts">
/**
 * @component LoginView
 * @description The user authentication view panel. Collects email credentials
 * and dispatches authentication operations. If successful, requests the mailbox
 * loader initializer from the API base.
 */

import { onMounted } from 'vue'
import { useAuthStore } from '../stores/auth'
import BrandMark from './BrandMark.vue'
import Icon from './Icon.vue'

/** Authentication store instance */
const auth = useAuthStore()

/** Native login endpoint: the form posts there, the server answers with a redirect */
const loginAction = `${API_BASE}/auth/login`

/** CSRF token from the csrf_token cookie, sent as a hidden form field (native forms cannot set headers) */
const csrfToken = document.cookie.match(/(?:^|;\s*)csrf_token=([^;]+)/)?.[1] ?? ''

/**
 * Handles the login form submission. Validates the fields; when they are valid the form
 * does a native POST (no preventDefault), so Chrome sees the navigation after the password
 * form and offers to save the password.
 */
function onSubmit(e: Event) {
  if (!auth.validateLogin()) {
    e.preventDefault()
    return
  }
  // Do not touch the inputs here: a disabled input is left out of the native POST body.
}

/** Shows the error after a failed native login redirect (/?login_error=1) */
onMounted(() => {
  const url = new URL(window.location.href)
  if (url.searchParams.has('login_error')) {
    auth.loginPwdBad = true
    auth.loginErr = 'Nome utente o password non corretti.'
    url.searchParams.delete('login_error')
    window.history.replaceState(null, '', url.pathname + url.search + url.hash)
  }
})
</script>

<template>
  <div class="login-page min-h-full flex flex-col items-center pt-[100px] px-6 pb-10">
    <form
      class="w-full max-w-[620px] bg-header-brand border border-header-line text-on-header login-shadow rounded-surface overflow-hidden"
      :action="loginAction"
      method="post"
      @submit="onSubmit"
      novalidate
    >
      <!-- Form flags for the server: CSRF token, native login redirect and "stay signed in" -->
      <input type="hidden" name="csrf_token" :value="csrfToken" />
      <input type="hidden" name="redirect" value="1" />
      <input type="hidden" name="remember" :value="auth.remember ? '1' : '0'" />
      <!-- Card header -->
      <div class="flex items-center gap-3 px-5 py-3.5 bg-header border-b border-header-line">
        <BrandMark :size="26" />
        <div class="text-[17px] font-bold tracking-tight">
          <b>Web</b>mail<span
            v-if="auth.appVersion"
            class="ml-1.5 text-[11px] font-normal text-on-header-muted font-mono"
            >{{ auth.appVersion }}</span
          >
        </div>
      </div>

      <!-- Card body -->
      <div class="px-7 pt-6 pb-6 flex flex-col gap-3.5">
        <!-- Error banner -->
        <div
          v-if="auth.loginErr"
          class="flex items-start gap-2 px-2.5 py-1.5 border border-on-header-err bg-header text-on-header rounded-control text-[12px] leading-snug"
        >
          <Icon name="alert-triangle" :size="14" class="text-on-header-err mt-0.5 flex-shrink-0" />
          <span>{{ auth.loginErr }}</span>
        </div>

        <!-- Username -->
        <div class="grid items-center gap-3.5" style="grid-template-columns: 110px 1fr">
          <label for="lgn-u" class="text-[12.5px] text-on-header-muted tracking-tight">Nome utente</label>
          <input
            id="lgn-u"
            name="username"
            type="email"
            autocomplete="email"
            autofocus
            :class="['login-input', { bad: auth.loginUserBad }]"
            v-model="auth.loginUser"
            @input="
              auth.loginUserBad = false;
              auth.loginErr = null
            "
            :disabled="auth.loginBusy"
          />
        </div>

        <!-- Password -->
        <div class="grid items-center gap-3.5" style="grid-template-columns: 110px 1fr">
          <label for="lgn-p" class="text-[12.5px] text-on-header-muted tracking-tight">Password</label>
          <input
            id="lgn-p"
            name="password"
            type="password"
            autocomplete="current-password"
            :class="['login-input', { bad: auth.loginPwdBad }]"
            v-model="auth.loginPwd"
            @input="
              auth.loginPwdBad = false;
              auth.loginErr = null
            "
            :disabled="auth.loginBusy"
          />
        </div>

        <!-- Stay signed in -->
        <div class="grid items-center gap-3.5" style="grid-template-columns: 110px 1fr">
          <span></span>
          <label class="flex items-center gap-2 text-[12.5px] text-on-header cursor-pointer select-none">
            <input type="checkbox" v-model="auth.remember" class="checkbox" />
            Rimani connesso
          </label>
        </div>

        <!-- Submit -->
        <div class="flex justify-center mt-4">
          <button
            type="submit"
            class="w-[140px] h-[28px] bg-surface-2 border border-header-line rounded-control text-fg text-[12.5px] font-semibold cursor-pointer inline-flex items-center justify-center gap-2 hover:bg-surface hover:border-action-2-hover-line disabled:text-fg-subtle disabled:cursor-wait"
            :disabled="auth.loginBusy"
          >
            <template v-if="auth.loginBusy">
              <svg
                class="w-3 h-3 animate-spin text-accent-strong"
                viewBox="0 0 40 40"
                fill="none"
                xmlns="http://www.w3.org/2000/svg"
              >
                <circle cx="20" cy="20" r="16" stroke="currentColor" stroke-width="6" stroke-opacity="0.25" />
                <path d="M20 4 A16 16 0 0 1 36 20" stroke="currentColor" stroke-width="6" stroke-linecap="round" />
              </svg>
              Accesso in corso…
            </template>
            <template v-else>Accedi</template>
          </button>
        </div>
      </div>
    </form>
  </div>
</template>
