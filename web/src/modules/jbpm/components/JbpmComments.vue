<template>
  <div class="flex flex-col">
    <div class="card">
      <h2 class="text-lg font-semibold mb-4">Comentarios</h2>
      <div class="flex items-start gap-2 mb-4">
        <div class="shrink-0 w-10 h-10 rounded-full border flex items-center justify-center">
          <UserIcon class="w-5 h-5" />
        </div>
        <textarea
          v-model="newComment"
          placeholder="Add a comment."
          class="w-full border rounded p-2 resize-none"
        ></textarea>
        <button @click="addComment" class="text-blue-600 text-2xl">
          <i class="pi pi-plus-circle" style="color: slateblue"></i>
        </button>
      </div>

      <div
        v-for="comment in sortedComments"
        :key="comment['comment-id']"
        class="flex gap-2 items-start mb-4"
      >
        <div class="shrink-0 w-10 h-10 rounded-full border flex items-center justify-center">
          <UserIcon class="w-5 h-5" />
        </div>
        <div class="flex-1">
          <div class="font-semibold">{{ comment['comment-added-by'] }}</div>
          <div class="text-sm">{{ comment.comment }}</div>
          <div class="text-xs text-gray-500">{{ timeAgo(comment['comment-added-at']) }}</div>
        </div>
        <button
          @click="removeComment(comment['comment-id'])"
          class="text-gray-400 hover:text-red-500"
        >
          <i class="pi pi-minus-circle" style="color: slateblue"></i>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { UserIcon } from 'lucide-vue-next'
import { useToast } from 'primevue/usetoast'
import JbpmCommentService from '../services/JbpmCommentService'
const toast = useToast()
const newComment = ref('')
let comments = ref([])
const user = JSON.parse(localStorage.getItem('app-user-info'))
const props = defineProps({
  containerId: {
    type: String,
    required: true,
  },
  taskInstanceId: {
    type: String,
    required: true,
  },
})
onMounted(async () => {
  allComment()
})
const allComment = async () => {
  const commentList = await JbpmCommentService.getAllComments(
    props.containerId,
    props.taskInstanceId,
  )
  comments.value = commentList['task-comment']
}
const addComment = async () => {
  if (!newComment.value.trim()) {
    toast.add({
      severity: 'error',
      summary: 'Error',
      detail: 'Ingrese commentario',
      life: 3000,
    })
    return
  }
  const commentData = {
    'comment-id': null,
    comment: newComment.value,
    'comment-added-by': user.username,
    'comment-added-at': {
      'java.util.Date': Date.now(),
    },
  }
  await JbpmCommentService.createComment(props.containerId, props.taskInstanceId, commentData)
  newComment.value = ''
  allComment()
}

const removeComment = async (id) => {
  await JbpmCommentService.deleteComment(props.containerId, props.taskInstanceId, id)
  allComment()
}

const sortedComments = computed(() => {
  return comments.value.slice().sort((a, b) => {
    const aTime =
      typeof a['comment-added-at'] === 'object'
        ? a['comment-added-at']['java.util.Date']
        : a.timestamp
    const bTime =
      typeof b['comment-added-at'] === 'object'
        ? b['comment-added-at']['java.util.Date']
        : b.timestamp
    return bTime - aTime
  })
})

const timeAgo = (date) => {
  const seconds = Math.floor((new Date() - new Date(date['java.util.Date'])) / 1000)
  const rtf = new Intl.RelativeTimeFormat('en', { numeric: 'auto' })
  if (seconds < 60) return rtf.format(-seconds, 'second')
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return rtf.format(-minutes, 'minute')
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return rtf.format(-hours, 'hour')
  const days = Math.floor(hours / 24)
  const years = Math.floor(days / 365)
  if (years >= 1) return rtf.format(-years, 'year')
  return rtf.format(-days, 'day')
}
</script>

<style scoped>
textarea:focus {
  outline: none;
  border-color: #3b82f6;
  box-shadow: 0 0 0 1px #3b82f6;
}
</style>
