<script setup lang="ts">
import { ApiClientError, useApi } from "~/composables/useApi";

interface BookingConflict {
  id?: string;
  booking_id?: string;
  face_id?: string;
  client_name?: string;
  status?: string;
  starts_at?: string;
  ends_at?: string;
  start_date?: string;
  end_date?: string;
}

interface AvailabilityResponse {
  conflicts: BookingConflict[];
}

interface SiteSummary {
  id: string;
  name: string;
  code?: string;
}

interface FaceSummary {
  id: string;
  site_id: string;
  label?: string;
  code?: string;
}

const route = useRoute();
const { request } = useApi();

const today = new Date().toISOString().slice(0, 10);
const nextMonth = new Date(Date.now() + 30 * 24 * 60 * 60 * 1000)
  .toISOString()
  .slice(0, 10);

const faceId = ref(
  typeof route.query.faceId === "string" ? route.query.faceId : "",
);
const fromDate = ref(
  typeof route.query.from === "string" ? route.query.from : today,
);
const toDate = ref(
  typeof route.query.to === "string" ? route.query.to : nextMonth,
);

const sites = ref<SiteSummary[]>([]);
const faces = ref<FaceSummary[]>([]);
const selectedSiteId = ref("");

const loading = ref(false);
const errorCode = ref<string | null>(null);
const errorMessage = ref<string | null>(null);
const conflicts = ref<BookingConflict[] | null>(null);

function formatPeriod(c: BookingConflict): string {
  const start = c.starts_at || c.start_date || "-";
  const end = c.ends_at || c.end_date || "-";
  return `${start} -> ${end}`;
}

async function loadInventorySelectors() {
  try {
    const data = await request<SiteSummary[] | { items?: SiteSummary[] }>(
      "/sites",
    );
    sites.value = Array.isArray(data) ? data : (data.items ?? []);
  } catch {
    // Keep manual Face UUID input available.
  }
}

async function loadFacesForSite(siteId: string) {
  faces.value = [];
  if (!siteId) return;
  try {
    const data = await request<FaceSummary[] | { items?: FaceSummary[] }>(
      `/sites/${siteId}/faces`,
    );
    faces.value = Array.isArray(data) ? data : (data.items ?? []);
    if (faces.value.length > 0 && !faceId.value) {
      faceId.value = faces.value[0].id;
    }
  } catch {
    // Keep manual faceId input usable.
  }
}

async function checkAvailability() {
  errorCode.value = null;
  errorMessage.value = null;
  conflicts.value = null;

  const trimmedFaceId = faceId.value.trim();
  if (!trimmedFaceId) {
    errorCode.value = "validation_failed";
    errorMessage.value = "Enter or select a face UUID first.";
    return;
  }
  if (!fromDate.value || !toDate.value || toDate.value < fromDate.value) {
    errorCode.value = "validation_failed";
    errorMessage.value = "Provide valid from and to dates (to >= from).";
    return;
  }

  loading.value = true;
  try {
    const data = await request<AvailabilityResponse>(
      `/faces/${encodeURIComponent(trimmedFaceId)}/availability`,
      {
        query: {
          from: fromDate.value,
          to: toDate.value,
        },
      },
    );
    conflicts.value = Array.isArray(data.conflicts) ? data.conflicts : [];
  } catch (err) {
    if (err instanceof ApiClientError) {
      errorCode.value = err.code;
      errorMessage.value = err.message;
    } else {
      errorCode.value = "network_error";
      errorMessage.value = "Unable to check face availability.";
    }
  } finally {
    loading.value = false;
  }
}

watch(selectedSiteId, (id) => {
  void loadFacesForSite(id);
});

onMounted(async () => {
  await loadInventorySelectors();
  if (faceId.value) {
    await checkAvailability();
  }
});
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight text-slate-900">
        Availability
      </h1>
      <p class="mt-1 text-sm text-slate-500">
        Check face date windows and active holds before converting to a booking.
      </p>
    </div>

    <form
      class="grid gap-4 rounded-xl border border-slate-200 bg-white p-5 shadow-xs md:grid-cols-5"
      @submit.prevent="checkAvailability"
    >
      <div v-if="sites.length > 0">
        <label
          class="block text-xs font-medium text-slate-700"
          for="site-select"
          >Site (optional)</label
        >
        <select
          id="site-select"
          v-model="selectedSiteId"
          class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-[#3b46a8] focus:outline-none"
        >
          <option value="">All / manual</option>
          <option v-for="s in sites" :key="s.id" :value="s.id">
            {{ s.name }}
          </option>
        </select>
      </div>

      <div v-if="faces.length > 0">
        <label
          class="block text-xs font-medium text-slate-700"
          for="face-select"
          >Face</label
        >
        <select
          id="face-select"
          v-model="faceId"
          class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-[#3b46a8] focus:outline-none"
        >
          <option v-for="f in faces" :key="f.id" :value="f.id">
            {{ f.label || f.code || f.id }}
          </option>
        </select>
      </div>

      <div :class="sites.length > 0 ? '' : 'md:col-span-2'">
        <label class="block text-xs font-medium text-slate-700" for="face-id"
          >Face UUID</label
        >
        <input
          id="face-id"
          v-model="faceId"
          type="text"
          required
          placeholder="xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
          class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm focus:border-[#3b46a8] focus:outline-none"
        />
      </div>

      <div>
        <label class="block text-xs font-medium text-slate-700" for="from-date"
          >From</label
        >
        <input
          id="from-date"
          v-model="fromDate"
          type="date"
          required
          class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-[#3b46a8] focus:outline-none"
        />
      </div>

      <div>
        <label class="block text-xs font-medium text-slate-700" for="to-date"
          >To</label
        >
        <input
          id="to-date"
          v-model="toDate"
          type="date"
          required
          class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-[#3b46a8] focus:outline-none"
        />
      </div>

      <div class="flex items-end md:col-span-5">
        <button
          type="submit"
          :disabled="loading"
          class="rounded-lg bg-[#3b46a8] px-4 py-2.5 text-sm font-medium text-white hover:bg-[#2f3885] disabled:opacity-60"
        >
          {{ loading ? "Checking…" : "Check availability" }}
        </button>
      </div>
    </form>

    <div
      v-if="errorMessage"
      class="rounded-xl border border-rose-200 bg-rose-50 p-4 text-sm text-rose-800"
    >
      <div class="font-mono text-xs uppercase tracking-wide text-rose-600">
        {{ errorCode }}
      </div>
      <div class="mt-1">{{ errorMessage }}</div>
    </div>

    <div
      v-if="conflicts !== null"
      class="space-y-4 rounded-xl border border-slate-200 bg-white p-5 shadow-xs"
    >
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div>
          <div
            class="text-xs font-medium uppercase tracking-wide text-slate-500"
          >
            Face {{ faceId }}
          </div>
          <div class="mt-0.5 text-sm text-slate-700">
            {{ fromDate }} to {{ toDate }}
          </div>
        </div>
        <span
          class="rounded-full px-3 py-1 text-xs font-medium"
          :class="
            conflicts.length === 0
              ? 'bg-emerald-50 text-emerald-700'
              : 'bg-amber-50 text-amber-800'
          "
        >
          {{
            conflicts.length === 0
              ? "Available"
              : `${conflicts.length} conflict(s)`
          }}
        </span>
      </div>

      <div v-if="conflicts.length > 0" class="overflow-x-auto">
        <table class="w-full text-left text-sm">
          <thead class="border-b border-slate-200 text-xs text-slate-500">
            <tr>
              <th class="py-2 pr-4">Period</th>
              <th class="py-2 pr-4">Status</th>
              <th class="py-2 pr-4">Client</th>
              <th class="py-2">Booking ID</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="(c, i) in conflicts" :key="c.id || c.booking_id || i">
              <td class="py-2 pr-4 font-mono text-xs">
                {{ formatPeriod(c) }}
              </td>
              <td class="py-2 pr-4">{{ c.status || "reserved" }}</td>
              <td class="py-2 pr-4">{{ c.client_name || "-" }}</td>
              <td class="py-2 font-mono text-xs">
                {{ c.booking_id || c.id || "-" }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
