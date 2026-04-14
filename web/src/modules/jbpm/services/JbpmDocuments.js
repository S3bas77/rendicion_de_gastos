import httpClient from './httpClient'

const API_PATH_DOCUMENTS = '/kie-server/services/rest/server/documents/'

const handleError = (error) => {
  console.error('API Error:', error.message)
  throw error
}

export const getAllComments = async (containerId, taskInstanceId) => {
  try {
    const response = await httpClient.get(
      `${API_PATH_DOCUMENTS}${containerId}/tasks/${taskInstanceId}/comments`,
    )

    return response.data
  } catch (error) {
    handleError(error)
  }
}
export const getCommentById = async (containerId, taskInstanceId, commentId) => {
  try {
    const response = await httpClient.get(
      `${API_PATH_DOCUMENTS}${containerId}/tasks/${taskInstanceId}/comments/${commentId}`,
    )
    return response.data
  } catch (error) {
    handleError(error)
  }
}

export const loadDocument = async (data) => {
  try {
    console.log('data', data);

    const response = await httpClient.post(`${API_PATH_DOCUMENTS}`, data)
    return response.data
  } catch (error) {
    handleError(error)
  }
}
export const deleteComment = async (containerId, taskInstanceId, commentId) => {
  try {
    const response = await httpClient.delete(
      `${API_PATH_DOCUMENTS}${containerId}/tasks/${taskInstanceId}/comments/${commentId}`,
    )
    return response.data
  } catch (error) {
    handleError(error)
  }
}
export default {
  getAllComments,
  getCommentById,
  loadDocument,
  deleteComment,
}
