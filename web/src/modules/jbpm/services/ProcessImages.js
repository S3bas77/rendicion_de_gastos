import httpClient from './httpClient'
const user = JSON.parse(localStorage.getItem('app-user-info'))
const handleError = (error) => {
  console.error('API Error:', error.message)
  throw error
}

const getProcessImages = async (containerId, processInstanceId) => {
  try {
    const response = await httpClient.get(`/kie/images/processes/instances`, {
      headers: {
        'x-api-kie': user.username,
        'x-containerId': containerId,
        'x-processInstanceId': processInstanceId,
      },
    })
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}

export default {
  getProcessImages,
}
