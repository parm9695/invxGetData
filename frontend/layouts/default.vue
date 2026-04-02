<script setup lang="ts">
import { computed } from 'vue'
import { useRuntimeConfig } from 'nuxt/app'
import { useRoute } from 'vue-router'

import { useAuth } from '../composables/useAuth'

const route = useRoute()
const runtimeConfig = useRuntimeConfig()
const { user, signOut } = useAuth()

const navItems = [
  { key: 'dashboard', label: 'Dashboard', to: '/', icon: 'dashboard' },
  { key: 'upload', label: 'Upload', to: '/upload', icon: 'cloud_upload' },
  { key: 'recipients', label: 'Recipients', to: '/recipients', icon: 'group' },
  { key: 'settings', label: 'Settings', to: '/settings', icon: 'settings' },
] as const

const activeSection = computed(() => {
  if (route.path.startsWith('/upload')) {
    return 'upload'
  }

  if (route.path.startsWith('/recipients')) {
    return 'recipients'
  }

  if (route.path.startsWith('/settings')) {
    return 'settings'
  }

  return 'dashboard'
})

const topbarTitle = computed(() => {
  switch (activeSection.value) {
    case 'upload':
      return 'Secure Upload'
    case 'recipients':
      return 'Distribution Protocol'
    case 'settings':
      return 'System Control'
    default:
      return 'Market Intelligence'
  }
})

const userLabel = computed(() => {
  return user.value?.email?.split('@')[0]?.replaceAll(/[._-]/g, ' ').toUpperCase() || 'ANALYST_01'
})

const userRole = computed(() => {
  return user.value?.email || 'Authenticated Session'
})

const userInitials = computed(() => {
  const source = userLabel.value.split(' ').filter(Boolean)

  if (!source.length) {
    return 'AL'
  }

  return source.slice(0, 2).map((part: string) => part[0]).join('')
})

const appVersionLabel = computed(() => {
  return String(runtimeConfig.public.appVersion || '0.0.0')
})
</script>

<template>
  <div class="ledger-page ledger-shell">
    <aside class="ledger-sidebar">
      <NuxtLink to="/" class="ledger-brand">
        <div class="ledger-brand-mark">
          <span class="material-symbols-outlined">account_balance_wallet</span>
        </div>

        <div class="ledger-brand-copy">
          <h1 class="ledger-brand-title">Thai Stock Research</h1>
          <div class="ledger-brand-tagline">© 2025 pcnt v {{ appVersionLabel }}</div>
        </div>
      </NuxtLink>

      <nav class="ledger-nav" aria-label="Primary navigation">
        <NuxtLink
          v-for="item in navItems"
          :key="item.key"
          :to="item.to"
          :class="['ledger-nav-link', { 'is-active': activeSection === item.key }]"
        >
          <span class="material-symbols-outlined ledger-nav-link__icon">{{ item.icon }}</span>
          <span class="ledger-nav-link__label">{{ item.label }}</span>
        </NuxtLink>
      </nav>

      <div class="ledger-user-card">
        <div class="ledger-avatar">{{ userInitials }}</div>

        <div class="ledger-user-meta">
          <p class="ledger-user-name">{{ userLabel }}</p>
          <p class="ledger-user-role">{{ userRole }}</p>
        </div>

        <button type="button" class="ledger-user-action" @click="signOut">Exit</button>
      </div>
    </aside>

    <div class="ledger-main">
      <header class="ledger-topbar">
        <div class="ledger-topbar-copy">
          <div>
            <h2 class="ledger-topbar-title">Thai Stock Research</h2>
            <div class="ledger-topbar-meta">{{ topbarTitle }}</div>
          </div>
        </div>

        <div class="ledger-topbar-actions">
          <label class="ledger-topbar-search">
            <span class="material-symbols-outlined">search</span>
            <input type="text" placeholder="Global ledger search..." />
          </label>

          <button type="button" class="ledger-icon-button" aria-label="Notifications">
            <span class="material-symbols-outlined">notifications</span>
          </button>

          <NuxtLink to="/settings" class="ledger-icon-button" aria-label="Settings">
            <span class="material-symbols-outlined">account_circle</span>
          </NuxtLink>
        </div>
      </header>

      <header class="ledger-mobile-topbar">
        <NuxtLink to="/" class="ledger-brand">
          <div class="ledger-brand-mark">
            <span class="material-symbols-outlined">account_balance_wallet</span>
          </div>

          <div class="ledger-brand-copy">
            <h1 class="ledger-brand-title">Thai Stock Research</h1>
          </div>
        </NuxtLink>

        <NuxtLink to="/settings" class="ledger-avatar">{{ userInitials }}</NuxtLink>
      </header>

      <div class="ledger-content">
        <slot />
      </div>
    </div>

    <nav class="ledger-bottom-nav" aria-label="Mobile navigation">
      <NuxtLink
        v-for="item in navItems"
        :key="`${item.key}-mobile`"
        :to="item.to"
        :class="['ledger-bottom-link', { 'is-active': activeSection === item.key }]"
      >
        <span class="material-symbols-outlined">{{ item.icon }}</span>
        <span class="ledger-bottom-link__label">{{ item.label }}</span>
      </NuxtLink>
    </nav>
  </div>
</template>