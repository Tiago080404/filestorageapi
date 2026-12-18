<template>
  <header
    class="fixed inset-x-0 top-0 z-50 flex items-center justify-between border-b border-neutral-200 bg-white/90 px-4 py-3 shadow-sm backdrop-blur-md"
  >
    <p><strong>{{ props.folderPath }}</strong></p>
    <div class="ml-auto flex items-center gap-3">
      <button
        type="button"
        aria-label="Datei hochladen"
        @click="$emit('upload')"
        class="group flex h-11 w-11 items-center justify-center rounded-full bg-neutral-900 transition hover:bg-neutral-700 active:scale-95 focus:outline-none focus-visible:ring-2 focus-visible:ring-neutral-400"
      >
        <img
          src="../assets/upload.png"
          alt=""
          class="h-5 w-5 brightness-0 invert transition-transform group-hover:-translate-y-0.5"
        />
      </button>

      <RouterLink
        to="/profile"
        aria-label="Zum Profil"
        class="rounded-full focus:outline-none focus-visible:ring-2 focus-visible:ring-neutral-400 focus-visible:ring-offset-2"
      >
        <img
         
          alt="Profil"
          class="h-10 w-10 rounded-full object-cover"
        />
      </RouterLink>
    </div>
  </header>
</template>

<script setup lang="ts">
defineEmits(["upload"]);

const props = defineProps(["folderPath"]);
</script>
