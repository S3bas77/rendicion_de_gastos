import httpClient from './httpClient'

const handleError = (error) => {
  console.error('API Error:', error.message)
  throw error
}
const user = JSON.parse(localStorage.getItem('app-user-info'))

const updateTask = async (containerId, taskId, status, variables) => {
  try {
    let body = variables ? variables : ''
    const response = await httpClient.put(`/kie/tasks/states`, body, {
      headers: {
        'x-containerId': containerId,
        'x-taskInstanceId': taskId,
        'x-status': status,
        'x-api-key': user.username,
      },
    })
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}
const getTaskInstance = async (containerId, taskId) => {
  try {
    const response = await httpClient.get(`/kie/tasks/instances`, {
      headers: {
        'x-containerId': containerId,
        'x-taskInstanceId': taskId,
        'x-api-key': user.username,
      },
    })
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}

export default {
  updateTask,
  getTaskInstance,
}
