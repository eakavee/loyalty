import config from '@oolio-group/config';
import { DynamoHelper } from '@oolio-group/dynamo-helper';

export const BO_DB_NAME = 'till-x-test-in';
export const BO_AWS_REGION = 'ap-southeast-1';

// Loyalty dynamo variable
export const LOY_DB_NAME = 'oolio-loyalty-dev';
export const LOY_AWS_REGION = 'ap-southeast-2';

const dynamoBO = new DynamoHelper(
  { ...config.table, name: BO_DB_NAME },
  BO_AWS_REGION,
  config.table.endpoint,
);

const dynamoLoyalty = new DynamoHelper(
  { ...config.table, name: LOY_DB_NAME },
  LOY_AWS_REGION,
  config.table.endpoint,
);

export const getAllOrganizationIds = async (): Promise<Array<string>> => {
  const orgs = await dynamoBO.query(
    {
      where: {
        gs2pk: 'organizations',
        gs2sk: {
          beginsWith: 'ACTIVE#',
        },
      },
    },
    'gsi2',
  );
  return orgs.map(x => x.id);
};

export async function getCustomers(orgId: string) {
  return dynamoBO.query<any>({
    where: {
      pk: `org#${orgId}#customers`,
      sk: {
        beginsWith: 'customer#',
      },
      isDeleted: false,
    },
  });
}

export async function createData(data: any) {
  return await dynamoLoyalty.batchPutItems(data);
}
