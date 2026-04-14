import { Calendar, ToggleSwitch } from 'primevue'
import { InputText } from 'primevue'
import { InputNumber } from 'primevue'
import JbpmFile from '../components/JbpmFile.vue'

export function resolveField(type) {
  switch (type) {
    case 'Boolean':
      return {
        component: ToggleSwitch,
        props: { binary: true },
      }

    case 'java.util.Date':
      return {
        component: Calendar,
        props: {
          dateFormat: 'dd/mm/yy',
          showIcon: true,
          showButtonBar: true,
        },
      }
      case 'org.jbpm.document.Document':
      return {
        component: JbpmFile,
        props: {
        },
      }

    case 'Integer':
    case 'Long':
    case 'Float':
    case 'Double':
      return {
        component: InputNumber,
        props: {},
      }

    default:
      return {
        component: InputText,
        props: {},
      }
  }
}
