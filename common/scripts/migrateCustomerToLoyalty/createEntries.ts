import { createData } from './dataConnector';
import members from './exports/mappedCustomers.json';
import balance from './exports/loyaltyBalance.json';

const BATCH_SIZE = 250;

// Processing in batches is required for large customer bases because AWS sometimes cannot process large chunks of data. Batch size is kept 250 but can be changed as needed
const processInBatches = async (dataArray, createFn) => {
  for (let i = 0; i < dataArray.length; i += BATCH_SIZE) {
    const batch = dataArray.slice(i, i + BATCH_SIZE);
    await createFn(batch);
  }
};

const createEntires = async () => {
  const filteredBalance = balance.filter(bal => bal != null);
  await processInBatches(members, createData);
  await processInBatches(filteredBalance, createData);
};

createEntires();
