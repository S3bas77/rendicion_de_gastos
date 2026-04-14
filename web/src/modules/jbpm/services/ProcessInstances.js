import httpClient from './httpClient'
const user = JSON.parse(localStorage.getItem('app-user-info'))
const handleError = (error) => {
  console.error('API Error:', error.message)
  throw error
}
const processCreate = async (containerId, processId, variables) => {
  try {
    const response = await httpClient.post(`/kie/processes/instances/correlation/start`, variables, {
      headers: {
        'x-userkie': user.username,
        'x-containerId': containerId,
        'x-processId': processId,
        'x-correlationKey': variables['codigo_solicitud']
      },
    })
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}
const getProcessInstancesVariables = async (containerId, processInstanceId) => {
  try {
    const response = await httpClient.get(`/kie/processes/instances/variables`, {
      headers: {
        'x-userkie': user.username,
        'x-containerId': containerId,
        'x-processInstanceId': processInstanceId,
      },
    })
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}
const getProcessInstance = async (containerId, processInstanceId) => {
  try {
    const response = await httpClient.get(`/kie/processes/instance`, {
      headers: {
        'x-userkie': user.username,
        'x-containerId': containerId,
        'x-processInstanceId': processInstanceId,
      },
    })
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}
const getProcessInstances = async (containerId,page,pageSize) => {
  try {
    const response = await httpClient.get(`/kie/processes/instances?page=${page}&pageSize=${pageSize}`, {
      headers: {
        'x-userkie': user.username,
        'x-containerId': containerId,
      },
    })
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}


export default {
  getProcessInstancesVariables,
  processCreate,
  getProcessInstance,
  getProcessInstances
}
