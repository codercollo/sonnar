<script setup lang="ts">
import type { Face, Site } from "~/types/api";

const props = defineProps<{
  sites: Site[];
  selectedSiteId?: string;
  faces?: Face[];
}>();

const emit = defineEmits<{
  selectSite: [siteId: string];
}>();

const drawerOpen = ref(false);

const activeSite = computed(
  () => props.sites.find((s) => s.id === props.selectedSiteId) ?? null,
);

function openSite(siteId: string) {
  emit("selectSite", siteId);
  drawerOpen.value = true;
}
</script>

<template>
  <div
    class="relative overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm"
  >
    <div
      class="flex items-center justify-between border-b border-slate-200 px-4 py-3"
    >
      <div>
        <h2 class="text-sm font-semibold text-slate-900">Inventory Map Pins</h2>
        <p class="text-xs text-slate-500">
          Select a pin to inspect coordinates and face specs.
        </p>
      </div>
      <span class="font-mono text-xs text-slate-500"
        >{{ sites.length }} sites</span
      >
    </div>

    <div class="grid gap-3 bg-[#eef2f7] p-4 sm:grid-cols-2 lg:grid-cols-3">
      <button
        v-for="site in sites"
        :key="site.id"
        type="button"
        class="flex flex-col items-start rounded-lg border px-3.5 py-3 text-left transition"
        :class="
          site.id === selectedSiteId
            ? 'border-[#3b46a8] bg-white ring-2 ring-[#3b46a8]/20'
            : 'border-slate-200 bg-white hover:border-slate-300'
        "
        @click="openSite(site.id)"
      >
        <span class="font-mono text-[11px] text-[#3b46a8]">{{
          site.code || site.id.slice(0, 8)
        }}</span>
        <span class="mt-0.5 text-sm font-semibold text-slate-900">{{
          site.name
        }}</span>
        <span class="mt-1 font-mono text-xs text-slate-500">
          {{
            site.lat !== undefined && site.lng !== undefined
              ? `${site.lat.toFixed(4)}, ${site.lng.toFixed(4)}`
              : "Coords pending"
          }}
        </span>
      </button>
    </div>

    <aside
      v-if="drawerOpen && activeSite"
      class="fixed inset-y-0 right-0 z-40 flex w-full max-w-md flex-col border-l border-slate-200 bg-white shadow-2xl"
    >
      <div
        class="flex items-center justify-between border-b border-slate-200 px-5 py-4"
      >
        <div>
          <p class="font-mono text-xs text-slate-500">
            {{ activeSite.code || activeSite.id }}
          </p>
          <h3 class="text-base font-semibold text-slate-900">
            {{ activeSite.name }}
          </h3>
        </div>
        <button
          type="button"
          class="rounded-lg border border-slate-300 px-2.5 py-1 text-xs text-slate-700 hover:bg-slate-50"
          @click="drawerOpen = false"
        >
          Close
        </button>
      </div>

      <div class="flex-1 space-y-5 overflow-y-auto p-5 text-sm">
        <dl
          class="divide-y divide-slate-100 rounded-lg border border-slate-200"
        >
          <div class="flex justify-between px-3.5 py-2.5">
            <dt class="text-slate-500">Coordinates</dt>
            <dd class="font-mono text-xs text-slate-900">
              {{ activeSite.lat ?? "—" }}, {{ activeSite.lng ?? "—" }}
            </dd>
          </div>
          <div class="flex justify-between px-3.5 py-2.5">
            <dt class="text-slate-500">Address</dt>
            <dd class="text-slate-900">{{ activeSite.address || "—" }}</dd>
          </div>
          <div class="flex justify-between px-3.5 py-2.5">
            <dt class="text-slate-500">Version</dt>
            <dd class="font-mono text-xs text-slate-900">
              {{ activeSite.version }}
            </dd>
          </div>
        </dl>

        <div class="space-y-2.5">
          <div class="flex items-center justify-between">
            <h4
              class="text-xs font-semibold uppercase tracking-wider text-slate-500"
            >
              Faces
            </h4>
            <NuxtLink
              :to="`/sites/${activeSite.id}`"
              class="text-xs font-medium text-[#3b46a8] hover:underline"
            >
              Manage site
            </NuxtLink>
          </div>
          <div
            v-for="face in faces ?? []"
            :key="face.id"
            class="rounded-lg border border-slate-200 p-3 text-xs"
          >
            <div
              class="flex items-center justify-between font-medium text-slate-900"
            >
              <span>{{ face.code }}</span>
              <span class="font-mono text-slate-500">{{
                face.facing || "Static"
              }}</span>
            </div>
            <div
              class="mt-1.5 flex flex-wrap gap-3 font-mono text-[11px] text-slate-600"
            >
              <span
                >{{ face.width_m ?? "—" }}m × {{ face.height_m ?? "—" }}m</span
              >
              <span>{{ face.illuminated ? "Illuminated" : "Non-lit" }}</span>
              <span v-if="face.digital_slots"
                >Slots: {{ face.digital_slots }}</span
              >
            </div>
          </div>
        </div>
      </div>
    </aside>
  </div>
</template>
