<script setup lang="ts">
import type { Booking, Client, Face, Site } from "~/types/api";
import { ApiClientError, useApi } from "~/composables/useApi";
import { formatNairobiDate } from "~/utils/format";

definePageMeta({ middleware: ["permission"], permissions: ["bookings:read"] });

const { request } = useApi();
const bookings = ref<Booking[]>([]);
const clients = ref<Client[]>([]);
const sites = ref<Site[]>([]);
const faces = ref<Face[]>([]);

const clientId = ref("");
const siteId = ref("");
const faceId = ref("");
const startDate = ref("2027-01-05");
const endDate = ref("2027-02-04");
const submitting = ref(false);
const feedback = ref<{
  type: "ok" | "err";
  code?: string;
  message: string;
} | null>(null);

async function loadAll() {
  const [bRes, cRes, sRes] = await Promise.all([
    request<{ bookings?: Booking[] }>("/bookings", {
      query: { page_size: 50 },
    }),
    request<{ clients?: Client[] }>("/clients", { query: { page_size: 100 } }),
    request<{ sites?: Site[] }>("/sites", { query: { page_size: 100 } }),
  ]);
  bookings.value = bRes?.bookings ?? [];
  clients.value = cRes?.clients ?? [];
  sites.value = sRes?.sites ?? [];
  if (!clientId.value && clients.value[0]) clientId.value = clients.value[0].id;
  if (!siteId.value && sites.value[0]) {
    siteId.value = sites.value[0].id;
    await loadFaces(siteId.value);
  }
}

async function loadFaces(id: string) {
  if (!id) return;
  const res = await request<{ faces?: Face[] }>(`/sites/${id}/faces`);
  faces.value = res?.faces ?? [];
  faceId.value = faces.value[0]?.id ?? "";
}

// Convert to Hold -> POST /bookings (returns 409 on overlap/race)
async function convertToHold() {
  submitting.value = true;
  feedback.value = null;
  try {
    const created = await request<Booking>("/bookings", {
      method: "POST",
      body: {
        client_id: clientId.value,
        face_id: faceId.value,
        start_date: startDate.value,
        end_date: endDate.value,
        status: "hold",
      },
    });
    bookings.value = [created, ...bookings.value];
    feedback.value = { type: "ok", message: `Hold created (${created.id}).` };
  } catch (err) {
    feedback.value =
      err instanceof ApiClientError
        ? { type: "err", code: err.code, message: err.message }
        : {
            type: "err",
            code: "request_failed",
            message: "Failed to create hold.",
          };
  } finally {
    submitting.value = false;
  }
}

async function transition(id: string, action: "confirm" | "cancel") {
  feedback.value = null;
  try {
    const updated = await request<Booking>(`/bookings/${id}/${action}`, {
      method: "POST",
    });
    bookings.value = bookings.value.map((b) => (b.id === id ? updated : b));
  } catch (err) {
    feedback.value =
      err instanceof ApiClientError
        ? { type: "err", code: err.code, message: err.message }
        : {
            type: "err",
            code: "request_failed",
            message: `Failed to ${action} booking.`,
          };
  }
}

watch(siteId, (id) => loadFaces(id));
onMounted(loadAll);
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight text-slate-900">
        Bookings & Holds
      </h1>
      <p class="text-sm text-slate-500">
        48-hour holds enforced by Postgres exclusion constraints[cite: 2].
      </p>
    </div>

    <div
      v-if="feedback"
      class="rounded-lg border px-4 py-3 text-sm"
      :class="
        feedback.type === 'ok'
          ? 'border-teal-200 bg-teal-50 text-teal-900'
          : 'border-rose-200 bg-rose-50 text-rose-800'
      "
    >
      <span v-if="feedback.code" class="font-mono text-xs"
        >{{ feedback.code }}: </span
      >{{ feedback.message }}
    </div>

    <form
      class="grid gap-3 rounded-xl border border-slate-200 bg-white p-4 shadow-sm md:grid-cols-6"
      @submit.prevent="convertToHold"
    >
      <select
        v-model="clientId"
        required
        class="rounded-lg border border-slate-300 px-3 py-2 text-sm"
      >
        <option value="" disabled>Client</option>
        <option v-for="c in clients" :key="c.id" :value="c.id">
          {{ c.name }}
        </option>
      </select>
      <select
        v-model="siteId"
        class="rounded-lg border border-slate-300 px-3 py-2 text-sm"
      >
        <option value="" disabled>Site</option>
        <option v-for="s in sites" :key="s.id" :value="s.id">
          {{ s.name }}
        </option>
      </select>
      <select
        v-model="faceId"
        required
        class="rounded-lg border border-slate-300 px-3 py-2 text-sm"
      >
        <option value="" disabled>Face</option>
        <option v-for="f in faces" :key="f.id" :value="f.id">
          {{ f.code }}
        </option>
      </select>
      <input
        v-model="startDate"
        type="date"
        required
        class="rounded-lg border border-slate-300 px-3 py-2 text-sm"
      />
      <input
        v-model="endDate"
        type="date"
        required
        class="rounded-lg border border-slate-300 px-3 py-2 text-sm"
      />
      <button
        type="submit"
        :disabled="submitting"
        class="rounded-lg bg-[#3b46a8] px-4 py-2 text-sm font-medium text-white hover:bg-[#2f3885] disabled:opacity-50"
      >
        {{ submitting ? "Holding…" : "Convert to Hold" }}
      </button>
    </form>

    <div
      class="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm"
    >
      <table class="min-w-full divide-y divide-slate-200 text-sm">
        <thead class="bg-slate-50 text-left text-xs uppercase text-slate-500">
          <tr>
            <th class="px-4 py-3">Booking</th>
            <th class="px-4 py-3">Period</th>
            <th class="px-4 py-3">Status</th>
            <th class="px-4 py-3 text-right">Actions</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="b in bookings" :key="b.id">
            <td class="px-4 py-2.5 font-mono text-xs">
              {{ b.id.slice(0, 8) }}…
            </td>
            <td class="px-4 py-2.5 text-xs">
              {{ formatNairobiDate(b.start_date) }} →
              {{ formatNairobiDate(b.end_date) }}
            </td>
            <td class="px-4 py-2.5">
              <span
                class="rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-medium text-slate-800"
                >{{ b.status }}</span
              >
            </td>
            <td class="space-x-2 px-4 py-2.5 text-right text-xs">
              <button
                v-if="b.status === 'hold'"
                type="button"
                class="rounded border border-slate-300 px-2.5 py-1 hover:bg-slate-50"
                @click="transition(b.id, 'confirm')"
              >
                Confirm
              </button>
              <button
                v-if="b.status === 'hold' || b.status === 'confirmed'"
                type="button"
                class="rounded border border-rose-200 px-2.5 py-1 text-rose-700 hover:bg-rose-50"
                @click="transition(b.id, 'cancel')"
              >
                Cancel
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
