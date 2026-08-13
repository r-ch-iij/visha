<template>
  <div class="markdown-body" v-html="html"></div>
</template>

<script setup>
import { computed } from 'vue'
import MarkdownIt from 'markdown-it'
import DOMPurify from 'dompurify'

const props = defineProps({
  source: { type: String, default: '' },
})

const md = new MarkdownIt({ linkify: true, breaks: true })

const html = computed(() => DOMPurify.sanitize(md.render(props.source || '')))
</script>
