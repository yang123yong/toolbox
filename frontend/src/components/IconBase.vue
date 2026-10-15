<script setup>
import {computed} from 'vue'

// 内置图标集。
//
// Info.Icon / CategoryMeta.Icon 中只存"图标标识"（key），具体路径由前端维护，
// 这样后端元数据不依赖任何图标库，缺失或写错时统一回落到 box 图标。
const ICONS = {
    box: ['M12 3l8 4.5v9L12 21l-8-4.5v-9L12 3z', 'M4 7.5l8 4.5 8-4.5M12 12v9'],
    braces: ['M9 4H8a3 3 0 0 0-3 3v3a2 2 0 0 1-2 2 2 2 0 0 1 2 2v3a3 3 0 0 0 3 3h1',
        'M15 4h1a3 3 0 0 1 3 3v3a2 2 0 0 0 2 2 2 2 0 0 0-2 2v3a3 3 0 0 1-3 3h-1'],
    binary: ['M7 5l2-1v11', 'M7 15h4', 'M14 9h3.5a1.5 1.5 0 0 1 0 3H15l3.5 4H14'],
    lock: ['M6 10h12v10H6z', 'M9 10V7a3 3 0 0 1 6 0v3'],
    shuffle: ['M4 7h3l10 10h3', 'M4 17h3l3-3M14 7h6M17 4l3 3-3 3M17 14l3 3-3 3'],
    sparkle: ['M12 3l1.9 5.1L19 10l-5.1 1.9L12 17l-1.9-5.1L5 10l5.1-1.9L12 3z',
        'M18 15.5l.9 2.1 2.1.9-2.1.9-.9 2.1-.9-2.1-2.1-.9 2.1-.9.9-2.1z'],
    text: ['M5 6h14M5 12h9M5 18h12'],
    clock: ['M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z', 'M12 7v5.4l3.4 2'],
    history: ['M12 4a8 8 0 1 0 7.4 5', 'M12 8v4.4l3 1.8', 'M19.5 4.5V9H15'],
    globe: ['M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z', 'M3 12h18',
        'M12 3c2.5 2.4 3.8 5.5 3.8 9s-1.3 6.6-3.8 9c-2.5-2.4-3.8-5.5-3.8-9S9.5 5.4 12 3z'],
    image: ['M4 5h16v14H4z', 'M4 15l4.5-4.5L12 14l3-3 5 5',
        'M9.5 8a1.4 1.4 0 1 1 0 2.8 1.4 1.4 0 0 1 0-2.8z'],
    file: ['M6 3h8l4 4v14H6z', 'M14 3v4h4'],
    code: ['M9 7l-5 5 5 5', 'M15 7l5 5-5 5'],
    activity: ['M22 12h-4l-3 9L9 3l-3 9H2'],
    monitor: ['M3 5h18v11H3z', 'M9 20h6M12 16v4'],
    plug: ['M9 3v6M15 3v6', 'M6 9h12v3a6 6 0 0 1-12 0V9z', 'M12 18v3'],
    search: ['M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14z', 'M16.2 16.2L21 21'],
    star: ['M12 4l2.5 5.2 5.5.8-4 3.9.95 5.5L12 16.8 7.05 19.4 8 13.9 4 10l5.5-.8L12 4z'],
    'star-on': ['M12 4l2.5 5.2 5.5.8-4 3.9.95 5.5L12 16.8 7.05 19.4 8 13.9 4 10l5.5-.8L12 4z'],
    grid: ['M4 4h7v7H4z', 'M13 4h7v7h-7z', 'M4 13h7v7H4z', 'M13 13h7v7h-7z'],
    chevron: ['M9 6l6 6-6 6'],
    'chevron-down': ['M6 9l6 6 6-6'],
    back: ['M19 12H5', 'M11 6l-6 6 6 6'],
    copy: ['M8 8h12v12H8z', 'M16 4H5a1 1 0 0 0-1 1v11h3'],
    check: ['M5 12.5l4.5 4.5L19 6.5'],
    close: ['M 18 6 L 6 18', 'M 6 6 L 18 18'],
    trash: ['M4 7h16', 'M9 7V4h6v3', 'M6 7l1 14h10l1-14'],
    popout: ['M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6', 'M15 3h6v6', 'M10 14L21 3'],
    settings: [
        'M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z',
        'M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z'
    ],
    shield: ['M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z'],
    key: ['m21 2-2 2m-1.5 1.5L13 10', 'M3 21l9-9', 'm15.5 8.5 3 3L22 8l-3-3z'],
    mqtt: ['M4 20h.01', 'M4 14a6 6 0 0 1 6 6', 'M4 9a11 11 0 0 1 11 11', 'M4 4a16 16 0 0 1 16 16'],
}

const FILLED = new Set(['star-on'])

const props = defineProps({
    name: {
        type: String,
        default: 'box',
    },
    size: {
        type: [Number, String],
        default: 16,
    },
})

const paths = computed(() => ICONS[props.name] || ICONS.box)
const filled = computed(() => FILLED.has(props.name))
</script>

<template>
  <svg
      :width="size"
      :height="size"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="1.7"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
  >
    <path v-for="(d, i) in paths" :key="i" :d="d" stroke="currentColor" :fill="filled ? 'currentColor' : 'none'"/>
  </svg>
</template>
