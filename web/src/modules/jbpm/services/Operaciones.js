import httpClient from './httpClient'

const handleError = (error) => {
  console.error('API Error:', error.message)
  throw error
}

export const crear = async (variables) => {
  try {
    const response = await httpClient.post(`/admin/definitions`, variables)
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}
export const actualizar = async (variables) => {
  try {
    let body = variables ? variables : ''
    const response = await httpClient.put(`/admin/definitions`, body)
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}
export const obtenerTodos = async () => {
  try {
    const response = await httpClient.get(`/admin/definitions`)
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}
export const obtenerPorId = async (id) => {
  try {
    const response = await httpClient.get(`/admin/definitions/${id}`)
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}
