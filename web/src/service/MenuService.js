import httpClient from './httpClient'

const handleError = (error) => {
  console.error('API Error:', error.message)
  throw error
}

export const getMenuByUser = async (userName) => {
  try {
    const response = await httpClient.get(`admin/menu`, {
      headers: {
        'x-api-key': userName,
      },
    })

    return response.data.data
  } catch (error) {
    handleError(error)
  }
}

export default {
  getMenuByUser,
}
