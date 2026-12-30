<script setup lang="ts">
import { ref } from 'vue';

const emit = defineEmits(["registered"])
let username = ref("")
let password = ref("")

const register = async () => {
  const response = await fetch(`${import.meta.env.VITE_API_URL}/api/login`, {
    method: "POST",
    body: JSON.stringify({
      username: username.value,
      password: password.value
    })
  })
  if (!response.ok) {
    console.log("res not ok")
  }


  emit("registered")
}
</script>
<template>
  <div class="flex items-center justify-center p-4">
    <div class="w-full max-w-sm rounded-xl bg-white p-8 flex-col flex gap-3">
      <input type="text" placeholder="username" class="rounded-lg border border-slate-300" v-model="username" />
      <input type="password" placeholder="password" class="rounded-lg border border-slate-300" v-model="password" />
      <button class="rounded-lg bg-blue-600 px-4 py-3 font-medium text-white hover:cursor-pointer" @click="register">
        Register </button>
    </div>
  </div>
</template>
