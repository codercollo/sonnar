<script setup lang="ts">
import type { Face, Site } from "~/types/api";
import { ApiClientError } from "~/composables/useApi";

definePageMeta({ middleware: ["permission"], permissions: ["sites:read"] });

const { request } = useApi();
const sites = ref<Site[]>([]);
const selectedSiteId = ref<string>("");
const faces = ref<Face[]>([]);
const name = ref("");
const code = ref("");
const address = ref("");
const errorDetail = ref<{ code: string; message: string } | null>(null);

async function loadSites() {
  const res = await request<{ sites?: Site[] }>("/sites", {
    query: { page_size: 100 },
  });
  sites.value = res?.sites ?? [];
  if (sites.value[0] && !selectedSiteId.value) {
    await selectSite(sites.value[0].id);
  }
}

async function selectSite(siteId: string) {
  selectedSiteId.value = siteId;
  const res = await request<{ faces?: Face[] }>(`/sites/${siteId}/faces`);
  faces.value = res?.faces ?? [];
}

async function createSite() {
  errorDetail.value = null;
  try {
    const created = await request<Site>("/sites", {
      method: "POST",
      body: {
        name: name.value.trim(),
        code: code.value.trim() || undefined,
        address: address.value.trim() || undefined,
      },
    });
    sites.value = [created, ...sites.value];
    name.value = "";
    code.value = "";
    address.value = "";
    await selectSite(created.id);
  } catch (err) {
    errorDetail.value =
      err instanceof ApiClientError
        ? { code: err.code, message: err.message }
        : { code: "request_failed", message: "Failed to create site." };
  }
}

onMounted(loadSites);
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-slate-900">
          Sites & Inventory
        </h1>
        <p class="text-sm text-slate-500">
          Billboards and wall wraps scoped to your organization.
        </p>
      </div>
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
      @submit.prevent="createSite"
    >
      <input
        v-model="name"
        required
        placeholder="Site name (e.g. Mombasa Rd)"
        class="rounded-lg border border-slate-300 px-3 py-2 text-sm"
      />
      <input
        v-model="code"
        placeholder="Site code"
        class="rounded-lg border border-slate-300 px-3 py-2 font-mono text-xs"
      />
      <input
        v-model="address"
        placeholder="Corridor / address"
        class="rounded-lg border border-slate-300 px-3 py-2 text-sm"
      />
      <button
        type="submit"
        class="rounded-lg bg-[#3b46a8] px-4 py-2 text-sm font-medium text-white hover:bg-[#2f3885]"
      >
        Add site
      </button>
    </form>

    <MapSiteMap
      :sites="sites"
      :selected-site-id="selectedSiteId"
      :faces="faces"
      @select-site="selectSite"
    />
  </div>
</template>
