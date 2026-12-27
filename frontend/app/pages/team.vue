<script setup lang="ts">
definePageMeta({ middleware: ["permission"], permissions: ["users:manage"] });

const { user } = useAuth();
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight text-slate-900">
        Team & Roles
      </h1>
      <p class="text-sm text-slate-500">
        Director, Sales, Operations, and Field Crew permissions.
      </p>
    </div>

    <div class="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
      <p class="text-xs font-medium uppercase tracking-wider text-slate-500">
        Current session
      </p>
      <p v-if="user" class="mt-2 text-sm text-slate-900">
        {{ user.email }} —
        <span class="font-mono text-xs text-[#3b46a8]">{{ user.role }}</span>
      </p>
      <p class="mt-3 text-xs text-slate-500">
        Invitation creation (`POST /invitations`) is pending backend router
        wiring; use the API/CLI for invites until that route is mounted.
      </p>
    </div>
  </div>
</template>
