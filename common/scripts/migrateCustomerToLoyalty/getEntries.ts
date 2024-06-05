import { writeFileSync } from 'fs';
import { mapCustomerToLoyaltyMember, mapLoyaltyMemberBalance } from './utils';
import { getCustomers } from './dataConnector';
import * as path from 'path';

let ORG_IDS = ['763feb8d-b93e-465c-af67-8e2c8aedb5d1'];

const handlers = async () => {
  const report = {
    totalOrgIdsProcessed: 0,
    orgDetails: [
      {
        orgId: '',
        numberOfCustomers: 0,
        numberOfMappedCustomers: 0,
        numberOfLoyaltyBalances: 0,
      },
    ],
  };

  // ORG_IDS = await getAllOrganizationIds();
  ORG_IDS.map(async (orgId: string, index: number) => {
    console.log('start', index);
    const allCustomers = await getCustomers(orgId);
    const mappedMembers = allCustomers.map(customer => {
      return mapCustomerToLoyaltyMember(customer);
    });
    const loyaltyBalance = allCustomers.map(customer => {
      return mapLoyaltyMemberBalance(customer);
    });

    report.totalOrgIdsProcessed++;
    const filteredBalance = loyaltyBalance.filter(bal => bal !== null);
    report.orgDetails.push({
      orgId,
      numberOfCustomers: allCustomers.length,
      numberOfMappedCustomers: mappedMembers.length,
      numberOfLoyaltyBalances: filteredBalance.length,
    });

    //help create a source of truth
    writeFileSync(
      path.join(__dirname, 'exports/existingCustomers.json'),
      JSON.stringify(allCustomers, null, 2),
    );
    //members mapped from existing customers that will go into loyalty database
    writeFileSync(
      path.join(__dirname, 'exports/mappedCustomers.json'),
      JSON.stringify(mappedMembers, null, 2),
    );
    //balance mapped from existing customers that will go into loyalty database
    writeFileSync(
      path.join(__dirname, 'exports/loyaltyBalance.json'),
      JSON.stringify(loyaltyBalance, null, 2),
    );

    //generate a report of the script ran
    writeFileSync(
      path.join(__dirname, 'exports/report.json'),
      JSON.stringify(report, null, 2),
    );
  });
};

handlers();
