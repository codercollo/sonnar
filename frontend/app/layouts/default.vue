<script setup lang="ts">
import { useAuth } from "~/composables/useAuth";

const route = useRoute();
const { user, logout } = useAuth();

const navItems = [
  { label: "Dashboard", to: "/" },
  { label: "Sites", to: "/sites" },
  { label: "Availability", to: "/availability" },
  { label: "Bookings", to: "/bookings" },
  { label: "Proposals", to: "/proposals" },
  { label: "Team", to: "/team" },
];

async function handleLogout() {
  await logout();
  await navigateTo("/login");
}
</script>

<template>
  <div class="min-h-screen bg-slate-50 text-slate-900">
    <header class="border-b border-slate-200 bg-white">
      <div
        class="mx-auto flex max-w-7xl items-center justify-between px-4 py-3"
      >
        <div class="flex items-center gap-6">
          <NuxtLink
            to="/"
            class="text-base font-semibold tracking-tight text-slate-900"
          >
            Sonnar
          </NuxtLink>
          <nav class="hidden items-center gap-4 text-sm md:flex">
            <NuxtLink
              v-for="item in navItems"
              :key="item.to"
              :to="item.to"
              class="rounded px-2 py-1 transition-colors"
              :class="
                route.path === item.to
                  ? 'bg-slate-900 text-white'
                  : 'text-slate-600 hover:bg-slate-100'
              "
            >
              {{ item.label }}
            </NuxtLink>
          </nav>
        </div>
        <div class="flex items-center gap-3 text-sm">
          <span v-if="user" class="text-slate-600">
            {{ user.email }}
            <span class="rounded bg-slate-100 px-1.5 py-0.5 text-xs">{{
              user.role
            }}</span>
          </span>
          <button
            type="button"
            class="rounded border border-slate-300 px-3 py-1.5 text-slate-700 hover:bg-slate-100"
            @click="handleLogout"
          >
            Sign out
          </button>
        </div>
      </div>
    </header>
    <main class="mx-auto max-w-7xl px-4 py-6">
      <slot />
    </main>
  </div>
</template>
