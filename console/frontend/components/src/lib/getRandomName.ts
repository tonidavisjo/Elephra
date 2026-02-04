import sample from 'lodash/sample';

import {ADJECTIVES, ELEPHRAS} from './constants/names';

const getRandomWorkspaceName = () => {
  const adjective = sample(ADJECTIVES);
  const elephra = sample(ELEPHRAS);
  return `${adjective}-${elephra}`;
};

export default getRandomWorkspaceName;
