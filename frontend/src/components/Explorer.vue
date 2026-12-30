<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import Datadisplayer from "./Datadisplayer.vue";
import FileUploader from "./FileUploader.vue";
import Navbar from "./Navbar.vue";
import Topbar from "./Topbar.vue";
import FolderCreator from "./FolderCreator.vue";

interface DirData {
  name: string;
  url: string;
  dir: boolean;
  path: string;
  fileType: string;
}
const validThumbnailFormat = [
  ".MOV",
  ".mp4",
  ".png",
  ".jpg",
  ".jpeg",
  ".JPG",
  "HEIC",
];
const selectedFile = ref("");
const fileType = ref("");
const onlyFilesData = ref<string[]>([]);
const apiUrl = import.meta.env.VITE_API_URL;

let dirs = ref<DirData[]>([]);
let fileIdx = ref(0);
let fileAdd = ref(false);
let currentPath = ref("");
let createFolder = ref(false);

onMounted(async () => {
  await getData();
  // getOnlyFiles();
});

const getData = async () => {
  currentPath.value = "";
  const response = await fetch(`${import.meta.env.VITE_API_URL}api/list`, {
    method: "GET",
    //credentials: "include",
  });
  dirs.value = await response.json();
  getOnlyFiles();
};

const getDir = async (path: string) => {
  console.log("getDir:", path);
  currentPath.value = path;
  const response = await fetch(
    `${import.meta.env.VITE_API_URL}api/list/${path}`,
    {
      method: "GET",
    },
  );
  dirs.value = await response.json();
  console.log(dirs.value);

  fileIdx.value = 0;
  getOnlyFiles();
};

const selectFile = (path: string) => {
  selectedFile.value = path;
  fileIdx.value = onlyFilesData.value.indexOf(path);
  console.log(selectedFile.value);
  if (selectedFile.value.includes("pdf")) {
    fileType.value = "pdf";
  } else if (
    selectedFile.value.includes("MOV") ||
    selectedFile.value.includes("mp4")
  ) {
    fileType.value = "vid";
  } else {
    fileType.value = "img";
  }

  console.log("path in explorer", path, "idx", fileIdx.value);
};

const getOnlyFiles = () => {
  onlyFilesData.value = [];
  for (let i = 0; i < dirs.value.length; i++) {
    if (dirs.value[i].dir === false) {
      onlyFilesData.value.push(dirs.value[i].path);
    }
  }
};
const next = () => {
  if (fileIdx.value === onlyFilesData.value.length - 1) {
    return;
  }
  fileIdx.value += 1;
  const dir = onlyFilesData.value[fileIdx.value];
  console.log("next: ", dir);
  selectFile(dir);
};
const backwards = () => {
  if (fileIdx.value === 0) {
    return;
  }
  fileIdx.value--;
  const dir = onlyFilesData.value[fileIdx.value];
  selectFile(dir);
};

const checkLastItem = computed(() => {
  if (fileIdx.value === onlyFilesData.value.length - 1) {
    return true;
  }
  return false;
});
const checkFirstItem = computed(() => {
  if (fileIdx.value === 0) {
    return true;
  }
  return false;
});
const closeViewer = async () => {
  selectedFile.value = "";
  fileType.value = "";
  fileIdx.value = 0;
  if (dirs.value[0].path.includes("/")) {
    await getDir(currentPath.value);
  } else {
    await getData();
  }
};
const closeUploader = async () => {
  fileAdd.value = false;
  if (dirs.value[0].path.includes("/")) {
    await getDir(currentPath.value);
  } else {
    await getData();
  }
};
const goFolder = async () => {
  let pos = currentPath.value.lastIndexOf("/");
  if (pos === -1) {
    //homedir
    await getData();
  } else {
    console.log(currentPath.value.slice(0, pos));
    currentPath.value = currentPath.value.slice(0, pos);
    await getDir(currentPath.value);
  }
};

const closeCreateFolder = async () => {
  createFolder.value = false
  if (dirs.value[0].path.includes("/")) {
    await getDir(currentPath.value)
  } else {
    await getData()
  }
}
</script>
<template>
  <div
    class="fixed inset-x-0 bottom-0 z-50 flex justify-center px-4 pb-[max(1rem,env(safe-area-inset-bottom))] pointer-events-none">
    <nav
      class="pointer-events-auto flex items-center gap-2 rounded-full border border-neutral-200 bg-white/90 px-3 py-2 shadow-lg shadow-black/5 backdrop-blur-md">
      <Navbar v-if="currentPath !== ''" @back="goFolder" />

      <button type="button" aria-label="Datei hochladen" @click="fileAdd = true"
        class="group flex h-12 w-12 items-center justify-center rounded-full bg-neutral-900 transition duration-200 ease-out hover:scale-105 hover:bg-neutral-700 active:scale-95 focus:outline-none focus-visible:ring-2 focus-visible:ring-neutral-400">
        <img src="../assets/uploadfile.svg" alt=""
          class="h-6 w-6 brightness-0 invert transition-transform duration-200 group-hover:-translate-y-0.5" />
      </button>
    </nav>
  </div>

  <img src="../assets/folder-plus.svg" @click="createFolder = true" class="w-10 h-20 fixed bottom-0 left-1" />

  <Topbar :folder-path="currentPath" @upload="fileAdd = true"></Topbar>
  <div class="flex flex-row flex-wrap gap-4 pt-20">
    <div v-for="data in dirs" class="flex flex-col items-center justify-center">
      <img @click="getDir(data.path)" class="w-20 h-30" v-if="data.dir === true" src="../assets/folder.svg" alt="" />
      <img v-else-if="validThumbnailFormat.includes(data.fileType)" @click="selectFile(data.path)" class="w-20 h-20 p-2"
        :src="`${apiUrl}api/preview/${data.name}`" loading="lazy" />
      <img v-else src="../assets/file.svg" @click="selectFile(data.path)" class="w-20 h-20 p-2" alt="" />
      <p class="w-20 text-center text-sm truncate">{{ data.name }}</p>
    </div>

    <div v-if="selectedFile">
      <Datadisplayer :key="selectedFile" v-if="selectedFile" :selectedFilePath="selectedFile" :file-type="fileType"
        @close="closeViewer"></Datadisplayer>
      <div
        class="fixed z-50 right-1 sm:right-2 md:right-4 bottom-4 sm:bottom-10 md:bottom-20 flex flex-col items-center">
        <img v-if="!checkLastItem" @click="next" src="../assets/next-svgrepo-com.svg"
          class="w-10 h-14 sm:w-14 sm:h-20 md:w-20 md:h-30" alt="" />
      </div>

      <div class="fixed z-50 left-1 sm:left-2 md:left-4 bottom-4 sm:bottom-10 md:bottom-20 flex flex-col items-center">
        <img v-if="!checkFirstItem" @click="backwards" src="../assets/back-light-svgrepo-com.svg"
          class="w-10 h-14 sm:w-14 sm:h-20 md:w-20 md:h-30" alt="" />
      </div>
    </div>
    <div v-if="fileAdd">
      <FileUploader @close="closeUploader" :folder-path="currentPath"></FileUploader>
    </div>
    <div v-if="createFolder">
      <FolderCreator @close="closeCreateFolder" :path="currentPath"></FolderCreator>
    </div>
  </div>
</template>
