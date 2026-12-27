<template>
  <div
    class="flex min-h-screen items-center justify-center bg-slate-100 px-4 py-10"
  >
    <div
      class="w-full max-w-md rounded-xl border border-slate-200 bg-white p-6 shadow-sm"
    >
      <div class="mb-6">
        <p class="text-xs font-medium uppercase tracking-wider text-slate-500">
          Sonnar
        </p>
      </div>
      <slot />
    </div>
  </div>
</template>
