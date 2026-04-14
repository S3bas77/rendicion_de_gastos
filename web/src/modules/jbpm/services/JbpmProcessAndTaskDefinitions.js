import httpClient from './httpClient'
const user = JSON.parse(localStorage.getItem('app-user-info'))
const handleError = (error) => {
  console.error('API Error:', error.message)
  throw error
}

const getProcessVariables = async (containerId, processId) => {
  try {
    const response = await httpClient.get(`/admin/process/variables/sync`, {
      headers: {
        'x-containerId': containerId,
        'x-processId': processId,
        'x-api-key': user.username,
      },
    })
    return response.data
  } catch (error) {
    handleError(error)
  }
}
const updateProcessVariables = async (data) => {
  try {
    const response = await httpClient.put(`/admin/variables/update`, data)
    return response.data
  } catch (error) {
    handleError(error)
  }
}
const getInputProcesses = async (processId) => {
  try {
    const response = await httpClient.get(`/admin/process/variables`, {
      headers: {
        'x-processId': processId,
      },
    })
    return response.data
  } catch (error) {
    handleError(error)
  }
}
const processTaskInputOutput = async (containerId, processId) => {
  try {
    const response = await httpClient.get(`/admin/task/input_output/sync`, {
      headers: {
        'x-api-key': user.username,
        'x-containerId': containerId,
        'x-processId': processId,
      },
    })
    return response.data
  } catch (error) {
    handleError(error)
  }
}
const updateTaskInputOutput = async (data) => {
  try {
    const response = await httpClient.put(`/admin/task/input_output/update`, data)
    return response.data
  } catch (error) {
    handleError(error)
  }
}
const getOutputTask = async (taskName, processId) => {
  try {
    const response = await httpClient.get(`/admin/task/output/${taskName}/${processId}`, {
      headers: {
        'x-taskName': user.username,
        'x-processId': processId,
      },
    })
    return response.data
  } catch (error) {
    handleError(error)
  }
}
const getFieldTask = async (containerId,processInstanceId, processId) => {
  try {
    const response = await httpClient.get(`/admin/field/task`, {
      headers: {
        'x-api-kie': user.username,
        'x-containerId': containerId,
        'x-processInstanceId': processInstanceId,
        'x-processId': processId,
      },
    })
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}

export default {
  getProcessVariables,
  updateProcessVariables,
  getInputProcesses,
  processTaskInputOutput,
  updateTaskInputOutput,
  getOutputTask,
  getFieldTask
}
