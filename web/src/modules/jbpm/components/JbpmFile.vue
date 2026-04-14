<script setup>
import { useToast } from 'primevue/usetoast'
import { ref } from 'vue'
import JbpmDocuments from '../services/JbpmDocuments'
import dayjs from 'dayjs'

const toast = useToast()
const fileupload = ref()

function upload() {
  fileupload.value.upload()
}

const archivos = ref([])
const emit = defineEmits(['update:modelValue'])

defineProps({
  mode: String,
})

const onUpload = async (event) => {
  const files = event.files
  try {
    for (const file of files) {
      const reader = new FileReader()
      reader.onload = async (e) => {
        archivos.value.push({
          'document-name': file.name,
          'document-link': null,
          'document-size': file.size,
          'document-last-mod': {
            'java.util.Date': Date.now(),
          },
          'document-content': e.target.result,
        })
        const payload = {
          'document-name': file.name,
          'document-link': null,
          'document-size': file.size,
          'document-last-mod': {
            'java.util.Date': Date.now(),
          },
          'document-content': e.target.result, // Base64 (data URL)
        }
        //for (const archivo of payload) {
        //  console.log('archivos', archivos.value.length)
        const base64Solo = payload['document-content'].split(',')[1]
        payload['document-content'] = base64Solo
        /*         const code = await JbpmDocuments.loadDocument(payload)
          .then((response) => {
            console.log('File uploaded successfully:', response)
            return response
          })
          .catch((error) => {
            console.error('Error uploading file:', error)
          }) */

        /*         const doc =
          payload['document-name'] +
          '####' +
          payload['document-size'] +
          '####' +
          formatFechaLarga(payload['document-last-mod']['java.util.Date']) +
          '####' +
          code */
        const doc = {
          identifier: generarUUID(),
          name: file.name,
          link: '',
          size: file.size,
          lastModified: obtenerFechaJbpm(),
          content: base64Solo,
          attributes: new Map(),
        }
        emit('update:modelValue', doc)
        // }
      }
      reader.readAsDataURL(file)
    }

    toast.add({ severity: 'info', summary: 'Success', detail: 'File Uploaded', life: 3000 })
  } catch (error) {
    toast.add({ severity: 'error', summary: 'Error', detail: 'File Upload Failed', life: 3000 })
  }
}
function removeFile(index) {
  archivos.value.splice(index, 1)
  toast.add({ severity: 'info', summary: 'Success', detail: 'File Removed', life: 3000 })
}
function generarUUID() {
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, c => {
    const r = Math.random() * 16 | 0;
    const v = c === 'x' ? r : (r & 0x3 | 0x8);
    return v.toString(16);
  });
}
function obtenerFechaJbpm() {
  const ahora = new Date()
  const pad = (n) => n.toString().padStart(2, '0')

  const año = ahora.getFullYear()
  const mes = pad(ahora.getMonth() + 1) // Enero = 0
  const dia = pad(ahora.getDate())

  const horas = pad(ahora.getHours())
  const minutos = pad(ahora.getMinutes())
  const segundos = pad(ahora.getSeconds())

  return `${año}-${mes}-${dia} ${horas}:${minutos}:${segundos}`
}
const formatFechaLarga = (timestamp) => dayjs(timestamp).format('YYYY-MM-DD HH:mm:ss')
function base64ToBytes(base64String) {
  const binaryString = atob(base64String) // Decodifica de Base64 a cadena binaria
  const length = binaryString.length
  const bytes = new Uint8Array(length)

  for (let i = 0; i < length; i++) {
    bytes[i] = binaryString.charCodeAt(i)
  }

  return bytes
}
</script>

<template>
  <div class="grid grid-cols-12 gap-8">
    <div class="col-span-full lg:col-span-6">
      <div class="card">
        <FileUpload
          v-if="mode == 'advanced'"
          name="archivos"
          @uploader="onUpload"
          :multiple="true"
          accept=".jpg,.jpeg,.png,.pdf"
          :maxFileSize="1000000"
          customUpload
          chooseLabel="Seleccionar archivos"
          uploadLabel="Agregar"
          cancelLabel="Cancelar"
        />
        <FileUpload
          v-if="mode == 'basic'"
          ref="fileupload"
          mode="basic"
          name="demo[]"
          accept="image/*"
          :maxFileSize="1000000"
          @uploader="onUpload"
          customUpload
        />
        <Button v-if="mode == 'basic'" label="Agregar" @click="upload" severity="secondary" />
        <DataView :value="archivos" :layout="'grid'">
          <template #grid="slotProps">
            <!--   <h4>{{ slotProps.data.name['name']  }}</h4> -->
            <div class="flex flex-col">
              <div v-for="(item, index) in slotProps.items" :key="index">
                <!-- <div class="text-lg font-medium mt-2">{{ item['name'] }}</div> -->
                <Chip
                  :label="item['document-name']"
                  :image="item['document-content']"
                  class="mr-2 mb-2"
                ></Chip>
                <button @click="removeFile(index)" class="text-gray-400 hover:text-red-500">
                  <i class="pi pi-minus-circle" style="color: slateblue"></i>
                </button>
              </div>
            </div>
          </template>
        </DataView>
      </div>
    </div>
  </div>
</template>
