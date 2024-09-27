import { writeFileSync } from 'fs';
import { mapCustomerToLoyaltyMember, mapLoyaltyMemberBalance } from './utils';
import { getCustomers } from './dataConnector';
import * as path from 'path';

// manually add org ids if you want to run the script for selected orgs only.
let ORG_IDS = [];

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

  // the line below runs the script for all organizations for a given environment.
  // ORG_IDS = await getAllOrganizationIds();
  ORG_IDS.map(async (orgId: string, index: number) => {
    console.log('start', index);
    const allCustomers = await getCustomers(orgId);
    // below line can be replaced if you want to run the script for a organization you have a CSV file for.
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
