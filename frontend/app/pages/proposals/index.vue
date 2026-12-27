<script setup lang="ts">
import type { Proposal } from "~/types/api";
import { ApiClientError, useApi } from "~/composables/useApi";

definePageMeta({ middleware: ["permission"], permissions: ["bookings:read"] });

const { request } = useApi();
const proposals = ref<Proposal[]>([]);
const title = ref("");
const faceId = ref("");
const clientId = ref("");
const startDate = ref("2027-01-05");
const endDate = ref("2027-02-04");
const mediaRentalKes = ref(180000);
const productionKes = ref(0);
const otherChargesKes = ref(0);
const errorDetail = ref<{ code: string; message: string } | null>(null);

async function loadProposals() {
  const res = await request<{ proposals?: Proposal[] }>("/proposals");
  proposals.value = res?.proposals ?? [];
}

async function createProposal() {
  errorDetail.value = null;
  try {
    const created = await request<Proposal>("/proposals", {
      method: "POST",
      body: {
        title: title.value.trim(),
        client_id: clientId.value.trim() || undefined,
        lines: [
          {
            face_id: faceId.value.trim(),
            start_date: startDate.value,
            end_date: endDate.value,
            media_rental_kes: Number(mediaRentalKes.value),
            production_kes: Number(productionKes.value),
            other_charges_kes: Number(otherChargesKes.value),
          },
        ],
      },
    });
    proposals.value = [created, ...proposals.value];
    title.value = "";
  } catch (err) {
    errorDetail.value =
      err instanceof ApiClientError
        ? { code: err.code, message: err.message }
        : { code: "request_failed", message: "Failed to create proposal." };
  }
}

async function revokeProposal(id: string) {
  await request<void>(`/proposals/${id}`, { method: "DELETE" });
  proposals.value = proposals.value.filter((p) => p.id !== id);
}

onMounted(loadProposals);
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight text-slate-900">
        Proposals
      </h1>
      <p class="text-sm text-slate-500">
        Create proposals with frozen CPM snapshots and share unguessable
        /p/[slug] links[cite: 2].
      </p>
    </div>

    <div
      v-if="errorDetail"
      class="rounded-lg border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800"
    >
      <span class="font-mono text-xs">{{ errorDetail.code }}</span
      >: {{ errorDetail.message }}
    </div>

    <form
      class="grid gap-3 rounded-xl border border-slate-200 bg-white p-4 shadow-sm md:grid-cols-4"
      @submit.prevent="createProposal"
    >
      <input
        v-model="title"
        required
        placeholder="Campaign title"
        class="rounded-lg border border-slate-300 px-3 py-2 text-sm"
      />
      <input
        v-model="faceId"
        required
        placeholder="Face UUID"
        class="rounded-lg border border-slate-300 px-3 py-2 font-mono text-xs"
      />
      <input
        v-model="mediaRentalKes"
        type="number"
        min="0"
        required
        placeholder="Media rental (KES)"
        class="rounded-lg border border-slate-300 px-3 py-2 text-sm"
      />
      <button
        type="submit"
        class="rounded-lg bg-[#3b46a8] px-4 py-2 text-sm font-medium text-white hover:bg-[#2f3885]"
      >
        Create proposal
      </button>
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
      <input
        v-model="productionKes"
        type="number"
        min="0"
        placeholder="Production (KES)"
        class="rounded-lg border border-slate-300 px-3 py-2 text-sm"
      />
      <input
        v-model="otherChargesKes"
        type="number"
        min="0"
        placeholder="Other charges (KES)"
        class="rounded-lg border border-slate-300 px-3 py-2 text-sm"
      />
    </form>

    <div class="space-y-3">
      <div
        v-for="p in proposals"
        :key="p.id"
        class="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-slate-200 bg-white p-4 shadow-sm"
      >
        <div>
          <div class="font-medium text-slate-900">{{ p.title }}</div>
          <div class="mt-0.5 font-mono text-xs text-slate-500">
            /p/{{ p.slug }}
          </div>
        </div>
        <div class="flex items-center gap-3 text-sm">
          <NuxtLink
            :to="`/p/${p.slug}`"
            class="rounded-lg border border-slate-300 px-3 py-1.5 hover:bg-slate-50"
          >
            Open share link
          </NuxtLink>
          <button
            type="button"
            class="rounded-lg border border-rose-200 px-3 py-1.5 text-rose-700 hover:bg-rose-50"
            @click="revokeProposal(p.id)"
          >
            Revoke
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
