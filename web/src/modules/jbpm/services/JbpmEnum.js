export const ProcessStatus = {
  ACTIVE: 'Active',
  ABORTED: 'Aborted',
  COMPLETED: 'Completed',
  PENDING: 'Pending',
  SUSPENDED: 'Suspended',
}

export const TaskStatus = {
  COMPLETED: 'Completed',
  CREATED: 'Created',
  ERROR: 'Error',
  CLOSED: 'Closed',
  WITH_ERRORS: 'With errors',
  IN_PROGRESS: 'InProgress',
  OBSOLETE: 'Obsolete',
  READY: 'Ready',
  RESERVED: 'Reserved',
  SUSPENDED: 'Suspended',
}
export const filterTaskStatus = [
  'Todos',
  'Completed',
 'Created',
  'Error',
  'Closed',
  'With errors',
   'InProgress',
  'Obsolete',
  'Ready',
  'Reserved',
   'Suspended',
]
export const ProcessStatusMap = new Map([
  [1, 'Active'],
  [2, 'Completed'],
  [3, 'Aborted'],
  ['PENDING', 'Pending'],
  ['SUSPENDED', 'Suspended'],
]);
