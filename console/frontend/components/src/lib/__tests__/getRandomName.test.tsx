import {ELEPHRAS, ADJECTIVES} from '../constants/names';
import getRandomName from '../getRandomName';

describe('getRandomName', () => {
  it('should generate a cute elephra name', () => {
    const name = getRandomName();
    const [adjective, elephra] = name.split('-');

    expect(ELEPHRAS).toContain(elephra);
    expect(ADJECTIVES).toContain(adjective);
  });
});
