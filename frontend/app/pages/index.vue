<script setup lang="ts">
import type { Booking, Proposal, Site } from "~/types/api";

const { user } = useAuth();
const { request } = useApi();

const siteCount = ref(0);
const bookingCount = ref(0);
const proposalCount = ref(0);

onMounted(async () => {
  const [s, b, p] = await Promise.allSettled([
    request<{ sites?: Site[] }>("/sites", { query: { page_size: 1 } }),
    request<{ bookings?: Booking[] }>("/bookings", { query: { page_size: 1 } }),
    request<{ proposals?: Proposal[] }>("/proposals"),
  ]);
  if (s.status === "fulfilled") siteCount.value = s.value?.sites?.length ?? 0;
  if (b.status === "fulfilled")
    bookingCount.value = b.value?.bookings?.length ?? 0;
  if (p.status === "fulfilled")
    proposalCount.value = p.value?.proposals?.length ?? 0;
});
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight text-slate-900">
        Dashboard
      </h1>
      <p class="text-sm text-slate-500">
        Signed in as {{ user?.email }} ({{ user?.role }}). Dedicated
        <code>/api/v1/dashboard</code> aggregation is pending backend wiring.
      </p>
    </div>

    <div class="grid gap-4 sm:grid-cols-3">
      <div class="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
        <p class="text-xs uppercase tracking-wider text-slate-500">
          Sites loaded
        </p>
        <p class="mt-2 font-mono text-2xl font-semibold text-slate-900">
          {{ siteCount }}
        </p>
      </div>
      <div class="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
        <p class="text-xs uppercase tracking-wider text-slate-500">
          Bookings loaded
        </p>
        <p class="mt-2 font-mono text-2xl font-semibold text-slate-900">
          {{ bookingCount }}
        </p>
      </div>
      <div class="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
        <p class="text-xs uppercase tracking-wider text-slate-500">Proposals</p>
        <p class="mt-2 font-mono text-2xl font-semibold text-slate-900">
          {{ proposalCount }}
        </p>
      </div>
    </div>
  </div>
</template>
