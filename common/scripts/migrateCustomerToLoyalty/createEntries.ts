import { createData } from './dataConnector';
import members from './exports/mappedCustomers.json';
import balance from './exports/loyaltyBalance.json';

const createEntires = async () => {
  const filteredBalance = balance.filter(bal => bal != null);
  await createData(members);
  await createData(filteredBalance);
};

createEntires();
