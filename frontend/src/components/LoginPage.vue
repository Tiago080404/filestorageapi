<script setup lang="ts">
import { ref } from "vue";
import { router } from "../router";

let username = ref("");
let password = ref("");
const emit = defineEmits(['register']);
const login = async () => {
  const response = await fetch(`${import.meta.env.VITE_API_URL}/api/login`, {
    method: "POST",
    body: JSON.stringify({
      username: username.value,
      password: password.value,
    }),
    credentials: "include",
  });

  const body = await response.text();
  if (!response.ok) {
    console.log(response.status, body);
    return;
  }
  router.push("/");
};
</script>
<template>
  <div class="flex items-center justify-center p-4">
    <div class="w-full max-w-sm rounded-xl bg-white p-8 flex-col flex gap-3">
      <input type="text" placeholder="username" class="rounded-lg border border-slate-300" v-model="username" />
      <input type="password" placeholder="password" class="rounded-lg border border-slate-300" v-model="password" />
      <button class="rounded-lg bg-blue-600 px-4 py-3 font-medium text-white hover:cursor-pointer" @click="login">
        Login
      </button>
      <div>
        <button @click="emit('register')">register</button>
      </div>
    </div>
  </div>
</template>
