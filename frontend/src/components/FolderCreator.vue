<script setup lang="ts">
import { ref } from "vue";

let dirName = ref("");
const emit = defineEmits(["close"]);
const props = defineProps(["path"]);

const createFolder = async () => {
  let newDir = props.path + "/" + dirName.value;

  const response = await fetch(
    `${import.meta.env.VITE_API_URL}/api/dir/create`,
    {
      method: "POST",
      credentials: "include",
      body: JSON.stringify({
        name: newDir,
      }),
    },
  );

  if (!response.ok) {
    console.log("createFolder did not work");
  }
  close();
};

const close = () => {
  emit("close");
};
</script>
<template>
  <div
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/70 backdrop-blur-sm"
  >
    <button
      class="fixed top-3 right-4 text-white text-xl w-9 h-9 flex items-center justify-center rounded-full bg-white/10 hover:bg-white/20 transition-colors"
      @click="close"
    >
      X
    </button>
    <div class="flex w-125 flex-col gap-5 rounded-2xl bg-white p-8 shadow-2xl">
      <div class="flex gap-3">
        <input type="text" placeholder="foldername" v-model="dirName" />
        <button @click="createFolder">create</button>
      </div>
    </div>
  </div>
</template>
