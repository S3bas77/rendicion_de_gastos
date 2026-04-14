import httpClient from './httpClient'

const API_PATH_CONTAINERS = '/kie-server/services/rest/server/containers/'
const API_PATH_QUERIES = '/kie-server/services/rest/server/queries/'

const handleError = (error) => {
  console.error('API Error:', error.message)
  throw error
}

export const getAllComments = async (containerId, taskInstanceId) => {
  try {
    const response = await httpClient.get(
      `${API_PATH_CONTAINERS}${containerId}/tasks/${taskInstanceId}/comments`,
    )

    return response.data
  } catch (error) {
    handleError(error)
  }
}
export const getCommentById = async (containerId, taskInstanceId, commentId) => {
  try {
    const response = await httpClient.get(
      `${API_PATH_CONTAINERS}${containerId}/tasks/${taskInstanceId}/comments/${commentId}`,
    )
    return response.data
  } catch (error) {
    handleError(error)
  }
}

export const createComment = async (containerId, taskInstanceId, comment) => {
  try {
    const response = await httpClient.post(
      `${API_PATH_CONTAINERS}${containerId}/tasks/${taskInstanceId}/comments`,
      comment,
    )
    return response.data
  } catch (error) {
    handleError(error)
  }
}
export const deleteComment = async (containerId, taskInstanceId, commentId) => {
  try {
    const response = await httpClient.delete(
      `${API_PATH_CONTAINERS}${containerId}/tasks/${taskInstanceId}/comments/${commentId}`,
    )
    return response.data
  } catch (error) {
    handleError(error)
  }
}
export default{
  getAllComments,
  getCommentById,
  createComment,
  deleteComment
}
