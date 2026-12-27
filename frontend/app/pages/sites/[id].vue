<script setup lang="ts">
import type { Face, Site } from "~/types/api";
import { ApiClientError } from "~/composables/useApi";

definePageMeta({ middleware: ["permission"], permissions: ["sites:read"] });

const route = useRoute();
const { request } = useApi();
const siteId = String(route.params.id || "");

const site = ref<Site | null>(null);
const faces = ref<Face[]>([]);
const faceCode = ref("");
const facing = ref("Northbound");
const widthM = ref(12);
const heightM = ref(6);
const illuminated = ref(true);
const errorDetail = ref<{ code: string; message: string } | null>(null);

async function load() {
  const [s, fRes] = await Promise.all([
    request<Site>(`/sites/${siteId}`),
    request<{ faces?: Face[] }>(`/sites/${siteId}/faces`),
  ]);
  site.value = s;
  faces.value = fRes?.faces ?? [];
}

async function addFace() {
  errorDetail.value = null;
  try {
    const created = await request<Face>(`/sites/${siteId}/faces`, {
      method: "POST",
      body: {
        code: faceCode.value.trim(),
        facing: facing.value.trim() || undefined,
        width_m: Number(widthM.value),
        height_m: Number(heightM.value),
        illuminated: illuminated.value,
      },
    });
    faces.value = [...faces.value, created];
    faceCode.value = "";
  } catch (err) {
    errorDetail.value =
      err instanceof ApiClientError
        ? { code: err.code, message: err.message }
        : { code: "request_failed", message: "Failed to create face." };
  }
}

onMounted(load);
</script>

<template>
  <div class="space-y-6">
    <div v-if="site" class="flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-slate-900">
          {{ site.name }}
        </h1>
        <p class="font-mono text-xs text-slate-500">
          {{ site.code || site.id }}
        </p>
      </div>
      <NuxtLink
        to="/sites"
        class="rounded-lg border border-slate-300 px-3 py-1.5 text-sm hover:bg-slate-50"
      >
        Back to sites
      </NuxtLink>
    </div>

    <div
      v-if="errorDetail"
      class="rounded-lg border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800"
    >
      <span class="font-mono text-xs">{{ errorDetail.code }}</span
      >: {{ errorDetail.message }}
    </div>

    <form
      class="grid gap-3 rounded-xl border border-slate-200 bg-white p-4 shadow-sm md:grid-cols-6"
      @submit.prevent="addFace"
    >
      <input
        v-model="faceCode"
        required
        placeholder="Face code (e.g. A1)"
        class="rounded-lg border border-slate-300 px-3 py-2 text-sm"
      />
      <input
        v-model="facing"
        placeholder="Facing"
        class="rounded-lg border border-slate-300 px-3 py-2 text-sm"
      />
      <input
        v-model="widthM"
        type="number"
        step="0.1"
        placeholder="Width (m)"
        class="rounded-lg border border-slate-300 px-3 py-2 text-sm"
      />
      <input
        v-model="heightM"
        type="number"
        step="0.1"
        placeholder="Height (m)"
        class="rounded-lg border border-slate-300 px-3 py-2 text-sm"
      />
      <label class="flex items-center gap-2 text-sm text-slate-700">
        <input v-model="illuminated" type="checkbox" />
        Illuminated
      </label>
      <button
        type="submit"
        class="rounded-lg bg-[#3b46a8] px-4 py-2 text-sm font-medium text-white hover:bg-[#2f3885]"
      >
        Add face
      </button>
    </form>

    <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
      <div
        v-for="f in faces"
        :key="f.id"
        class="rounded-xl border border-slate-200 bg-white p-4 shadow-sm"
      >
        <div class="font-semibold text-slate-900">{{ f.code }}</div>
        <div class="mt-1 font-mono text-xs text-slate-500">
          {{ f.facing || "Static" }} · {{ f.width_m ?? "—" }}m ×
          {{ f.height_m ?? "—" }}m
        </div>
      </div>
    </div>
  </div>
</template>
