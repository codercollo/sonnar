<template>
  <div class="min-h-screen bg-white text-slate-900">
    <header class="border-b border-slate-200">
      <div
        class="mx-auto flex max-w-5xl items-center justify-between px-4 py-4"
      >
        <span class="text-sm font-semibold tracking-tight"
          >Sonnar Proposal</span
        >
        <span class="text-xs text-slate-500">Read-only share view</span>
      </div>
    </header>
    <main class="mx-auto max-w-5xl px-4 py-8">
      <slot />
    </main>
  </div>
</template>
