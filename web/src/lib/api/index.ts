// Public entry point for the Holdfast API client. Import the grouped `api` object
// (`import { api } from '$lib/api'`) or individual helpers as needed.

import * as auth from './auth';
import * as users from './users';
import * as files from './files';
import * as library from './library';
import * as share from './share';

export { ApiError } from './client';
export * from './types';

export const api = {
	...auth,
	...users,
	...files,
	...library,
	...share
};
