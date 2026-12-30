<script setup lang="ts">
import { ref } from "vue";
import LoginPage from "../components/LoginPage.vue";
import RegisterPage from "../components/RegisterPage.vue";

let reg = ref(false)
</script>
<template>
  <main class="flex min-h-screen items-center justify-center bg-slate-100 p-4">
    <RegisterPage v-if="reg" @registered="reg = false"></RegisterPage>
    <LoginPage @register="reg = true" v-else></LoginPage>
  </main>
</template>
