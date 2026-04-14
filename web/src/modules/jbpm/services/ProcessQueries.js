import httpClient from './httpClient'
const user = JSON.parse(localStorage.getItem('app-user-info'))
const handleError = (error) => {
  console.error('API Error:', error.message)
  throw error
}

const getProcessDefinitions = async () => {
  try {
    const response = await httpClient.get(`/kie/processes/queries/definitions`, {
      headers: {
        'x-userkie': user.username,
      },
    })
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}

const getProcessInstances = async (statusInstance) => {
  try {
    const response = await httpClient.get(`/kie/processes/queries/instances`, {
      headers: {
        'x-userkie': user.username,
        'x-status': statusInstance,
      },
    })
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}
function hasRole(requiredRoles = []) {
  return requiredRoles.some((role) => roles.includes(role))
}
const taskAll=async(statusTask)=>{
  const roles = user.roles

  if (roles.includes('process-admin')) {
    return getTaskInstacesAdmins("Created,Ready,Reserved,InProgress,Suspended,Completed,Failed,Error,Exited,Obsolete")
  }
  return getTaskInstacesPotOwners(statusTask)
}
const getTaskInstacesAdmins = async (statusTask) => {
  try {
    const response = await httpClient.get(`/kie/tasks/instances/admins`, {
      headers: {
        'x-userkie': user.username,
        'x-status': statusTask,
      },
    })
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}
const getTaskInstacesPotOwners = async (statusTask) => {
  try {
    const response = await httpClient.get(`/kie/tasks/instances/pot-owners`, {
      headers: {
        'x-userkie': user.username,
        'x-status': statusTask,
      },
    })
    return response.data.data
  } catch (error) {
    handleError(error)
  }
}

export default {
  getProcessDefinitions,
  getProcessInstances,
  getTaskInstacesAdmins,
  getTaskInstacesPotOwners,
  taskAll
}
