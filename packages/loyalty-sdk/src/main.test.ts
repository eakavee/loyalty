import { Order } from '@oolio-group/oom-types';
import { LoyaltyApi } from './main';
import fetchMock from 'jest-fetch-mock';
import { EnrollmentSource, Member } from './types';

describe('Loyalty request URL and headers', () => {
  const api = new LoyaltyApi({
    baseUrl: 'https://loyalty.oolio.dev/api/v0/',
    organization: '#org-test',
    token: 'test-token',
  });
  beforeEach(() => {
    fetchMock.mockResponse(() => {
      return Promise.resolve({
        body: JSON.stringify({
          availableBalance: 0,
          lifeTimeBalance: 0,
        }),
      });
    });
  });

  it('should build proper url path without duplicated slashes', async () => {
    await api.getMemberBalance('@test-mem-id');
    expect(fetchMock).toHaveBeenCalledTimes(1);
    const params = fetchMock.mock.calls[0];
    // ensure url is properly build and encoded
    expect(params[0]).toEqual(
      `https://loyalty.oolio.dev/api/v0/organization/${encodeURIComponent(
        '#org-test',
      )}/members/${encodeURIComponent('@test-mem-id')}/balance`,
    );
  });

  it('should include token in Authorization header', async () => {
    await api.getMemberBalance('test-mem-id');
    expect(fetchMock).toHaveBeenCalledTimes(1);
    const params = fetchMock.mock.calls[0];
    expect(params[1]).toHaveProperty('headers');
    expect(params[1]?.headers).toEqual(
      expect.objectContaining({ Authorization: 'Bearer test-token' }),
    );
  });

  it('should work with a token store', async () => {
    const api = new LoyaltyApi({
      baseUrl: 'https://loyalty.oolio.dev/api/v0/',
      organization: 'test',
      tokenStore: {
        getToken() {
          return 'test-token-from-store';
        },
      },
    });

    await api.getMemberBalance('test-mem-id');
    expect(fetchMock).toHaveBeenCalledTimes(1);
    const params = fetchMock.mock.calls[0];
    expect(params[1]).toHaveProperty('headers');
    expect(params[1]?.headers).toEqual(
      expect.objectContaining({
        Authorization: 'Bearer test-token-from-store',
      }),
    );
  });

  it('should allow using custom authorization header', async () => {
    const customHeader = 'Basic abcxyz';
    const api = new LoyaltyApi({
      baseUrl: 'https://loyalty.oolio.dev/api/v0/',
      organization: 'test',
      authorizationHeader: customHeader,
    });

    await api.getMemberBalance('test-mem-id');
    expect(fetchMock).toHaveBeenCalledTimes(1);
    const params = fetchMock.mock.calls[0];
    expect(params[1]).toHaveProperty('headers');
    expect(params[1]?.headers).toEqual(
      expect.objectContaining({
        Authorization: customHeader,
      }),
    );
  });

  it('should throw error for non-2xx response', async () => {
    fetchMock.mockResponse(() => {
      return Promise.resolve({
        init: {
          status: 400,
        },
        body: JSON.stringify({
          status: 'Failure',
          message: 'Something went wrong',
        }),
      });
    });

    expect(api.getMemberBalance('@test-mem-id')).rejects.toEqual(
      expect.objectContaining({
        message: 'Bad Request',
        body: {
          status: 'Failure',
          message: 'Something went wrong',
        },
      }),
    );
  });

  it('should ignore null or undefined params', async () => {
    await api.searchMembers('test', null as unknown as number, undefined);
    expect(fetchMock).toHaveBeenCalledWith(
      `https://loyalty.oolio.dev/api/v0/organization/${encodeURIComponent(
        '#org-test',
      )}/members/search?query=test`,
      expect.anything(),
    );
  });

  it('should encode query params if provided', async () => {
    await api.searchMembers('test+-');
    expect(fetchMock).toHaveBeenCalledWith(
      `https://loyalty.oolio.dev/api/v0/organization/${encodeURIComponent(
        '#org-test',
      )}/members/search?query=test%2B-`,
      expect.anything(),
    );
  });
});

describe('API integrations - valid endpoints and methods', () => {
  const api = new LoyaltyApi({
    baseUrl: 'https://loyalty.oolio.dev/api/v0',
    token: 'test-token',
    organization: 'test-cafe',
  });
  const memberId = 'test-mem-id';
  const order: Order = {
    id: 'test-order',
    externalOrderRef: 'test-order-ext-id',
    posDisplayId: 'NO-0001',
    posLocationId: 'test-store',
  } as Order;

  beforeAll(() => {
    // mock successfull API calls
    fetchMock.mockResponse('{}', { status: 200 });
  });

  it('should fire a GET to get balance', async () => {
    await api.getMemberBalance(memberId);
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/test-mem-id/balance',
      expect.objectContaining({
        method: 'GET',
      }),
    );
  });

  it('should throw an error when getting balance without member ID', () => {
    expect(() => api.getMemberBalance('')).toThrow(
      expect.objectContaining({ message: 'Member ID is required' }),
    );
  });

  it('should fire a GET to get available rewards', async () => {
    await api.getMemberAvailableRewards(memberId);
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/test-mem-id/rewards',
      expect.objectContaining({
        method: 'GET',
      }),
    );
  });

  it('should fire a GET to with location ID param get available rewards by location', async () => {
    await api.getMemberAvailableRewards(memberId, 'test-cafe');
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/test-mem-id/rewards?locationId=test-cafe',
      expect.objectContaining({
        method: 'GET',
      }),
    );
  });

  it('should throw an error when getting rewards without member ID', () => {
    expect(() => api.getMemberAvailableRewards('')).toThrow(
      expect.objectContaining({ message: 'Member ID is required' }),
    );
  });

  it('should fire a POST with order to estimate earning points', async () => {
    await api.estimateEarningPoints(memberId, order);
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/test-mem-id/estimate-points',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify(order),
      }),
    );
  });

  it('should throw errors when estimate points without valid params', () => {
    expect(() => api.estimateEarningPoints('', order)).toThrow(
      expect.objectContaining({ message: 'Member ID is required' }),
    );
    expect(() =>
      api.estimateEarningPoints(memberId, undefined as unknown as Order),
    ).toThrow(
      expect.objectContaining({ message: 'Order can not be null or empty' }),
    );
    expect(() => api.estimateEarningPoints(memberId, {} as Order)).toThrow(
      expect.objectContaining({ message: 'Order can not be null or empty' }),
    );
  });

  it('should fire a POST with order to estimate redemptions', async () => {
    await api.estimateRedemptions(memberId, order);
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/test-mem-id/estimate-redemption',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify(order),
      }),
    );
  });

  it('should throw errors when estimate redemptions without valid params', () => {
    expect(() => api.estimateRedemptions('', order)).toThrow(
      expect.objectContaining({ message: 'Member ID is required' }),
    );
    expect(() =>
      api.estimateRedemptions(memberId, undefined as unknown as Order),
    ).toThrow(
      expect.objectContaining({ message: 'Order can not be null or empty' }),
    );
    expect(() => api.estimateRedemptions(memberId, {} as Order)).toThrow(
      expect.objectContaining({ message: 'Order can not be null or empty' }),
    );
  });

  it('should fire a GET to get loyalty program', async () => {
    await api.getLoyaltyProgram();
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/program',
      expect.objectContaining({
        method: 'GET',
      }),
    );
  });

  it('should fire a GET to get event base reward rules', async () => {
    await api.getEventBaseRewardRules();
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/reward-rule/event-based',
      expect.objectContaining({
        method: 'GET',
      }),
    );
  });

  it('should fire a POST to estimate loyalty snapshot', async () => {
    await api.estimateSnapshot(memberId, 100, order);
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/test-mem-id/estimate',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({ currentBalance: 100, order }),
      }),
    );
  });

  it('should throw errors when estimate snapshot without valid params', () => {
    expect(() => api.estimateSnapshot('', 100, order)).toThrow(
      expect.objectContaining({ message: 'Member ID is required' }),
    );
    expect(() =>
      api.estimateSnapshot(memberId, undefined as unknown as number, order),
    ).toThrow(
      expect.objectContaining({ message: 'Current Balance is required' }),
    );
    expect(() =>
      api.estimateSnapshot(memberId, 100, undefined as unknown as Order),
    ).toThrow(
      expect.objectContaining({ message: 'Order can not be null or empty' }),
    );
    expect(() => api.estimateSnapshot(memberId, 100, {} as Order)).toThrow(
      expect.objectContaining({ message: 'Order can not be null or empty' }),
    );
  });

  it('should fire a POST to enroll member', async () => {
    await api.enrollMember(memberId, true, EnrollmentSource.KIOSK);
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/test-mem-id/enroll',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({ enrolled: true, enrolledThrough: 'Kiosk' }),
      }),
    );
  });

  it('should throw errors when estimate snapshot without valid params', () => {
    expect(() => api.enrollMember('', true)).toThrow(
      expect.objectContaining({ message: 'Member ID is required' }),
    );
    expect(() =>
      api.enrollMember(memberId, undefined as unknown as boolean),
    ).toThrow(
      expect.objectContaining({ message: 'Enrollment flag is required' }),
    );
  });

  it('should fire a GET to get member activity without query params', async () => {
    await api.getMemberActivity(memberId);
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/test-mem-id/activities',
      expect.objectContaining({
        method: 'GET',
      }),
    );
  });

  it('should fire a GET to get member activity with query params', async () => {
    await api.getMemberActivity(memberId, 10, 'next-cursor-id');
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/test-mem-id/activities?limit=10&cursor=next-cursor-id',
      expect.objectContaining({
        method: 'GET',
      }),
    );
  });

  it('should throw an error when getting activity without member ID', () => {
    expect(() => api.getMemberActivity('')).toThrow(
      expect.objectContaining({ message: 'Member ID is required' }),
    );
  });

  it('should fire a GET to search members', async () => {
    await api.searchMembers('test', 10, 'next-cursor-id');
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/search?query=test&limit=10&cursor=next-cursor-id',
      expect.objectContaining({
        method: 'GET',
      }),
    );
  });

  it('should fire a POST to create member', async () => {
    const member = { firstName: 'Test', lastName: 'Member' };
    await api.createMember(member);
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/members',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify(member),
      }),
    );
  });

  it('should throw an error when creating member without data', () => {
    expect(() => api.createMember(undefined as unknown as Member)).toThrow(
      expect.objectContaining({ message: 'Member data is required' }),
    );
  });

  it('should fire a PATCH to update member', async () => {
    const member = { firstName: 'Test', lastName: 'Member' };
    await api.updateMember(memberId, member);
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/test-mem-id',
      expect.objectContaining({
        method: 'PATCH',
        body: JSON.stringify(member),
      }),
    );
  });

  it('should throw errors when updating member without required params', () => {
    expect(() => api.updateMember('', undefined as unknown as Member)).toThrow(
      expect.objectContaining({ message: 'Member ID is required' }),
    );

    expect(() =>
      api.updateMember(memberId, undefined as unknown as Member),
    ).toThrow(expect.objectContaining({ message: 'Member data is required' }));
  });

  it('should fire a GET to the correct URL to get member details', async () => {
    await api.getMember(memberId);
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/test-mem-id',
      expect.objectContaining({
        method: 'GET',
      }),
    );
  });

  it('should throw errors when getting member without required params', () => {
    expect(() => api.getMember('')).toThrow(
      expect.objectContaining({ message: 'Member ID is required' }),
    );

    expect(() => api.getMember(undefined as unknown as string)).toThrow(
      expect.objectContaining({ message: 'Member ID is required' }),
    );
  });

  it('should fire a GET to the correct URL to get organization earning rule', async () => {
    await api.getEarningRules();
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/earning-rule',
      expect.objectContaining({
        method: 'GET',
      }),
    );
  });

  it('should throw errors when sending summary without required params', () => {
    expect(() => api.sendRewardSummary('')).toThrow(
      expect.objectContaining({ message: 'Identifier is required' }),
    );

    expect(() => api.sendRewardSummary(undefined as unknown as string)).toThrow(
      expect.objectContaining({ message: 'Identifier is required' }),
    );
  });

  it('should fire a POST to the correct URL to send reward summary', async () => {
    await api.sendRewardSummary('mem@email.com');
    expect(fetchMock).toHaveBeenCalledWith(
      `https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/reward-summary?identifier=${encodeURIComponent(
        'mem@email.com',
      )}`,
      expect.objectContaining({
        method: 'POST',
      }),
    );
  });

  it('should fire a GET to lookup member by query params', async () => {
    await api.lookupMember({ email: 'test@email.com' });
    expect(fetchMock).toHaveBeenCalledWith(
      `https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/lookup?email=${encodeURIComponent(
        'test@email.com',
      )}`,
      expect.objectContaining({
        method: 'GET',
      }),
    );

    await api.lookupMember({ phone: '+61 2312312' });
    expect(fetchMock).toHaveBeenCalledWith(
      `https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/lookup?phone=${encodeURIComponent(
        '+61 2312312',
      )}`,
      expect.objectContaining({
        method: 'GET',
      }),
    );

    await api.lookupMember({ code: 'ly123456890' });
    expect(fetchMock).toHaveBeenCalledWith(
      `https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/lookup?code=${encodeURIComponent(
        'ly123456890',
      )}`,
      expect.objectContaining({
        method: 'GET',
      }),
    );
  });

  it('should throw error when looking up member without query params', () => {
    expect(() => api.lookupMember({})).toThrow(
      expect.objectContaining({ message: 'Phone, email or code is required' }),
    );

    expect(() => api.lookupMember(undefined as never)).toThrow(
      expect.objectContaining({ message: 'Phone, email or code is required' }),
    );

    expect(() => api.lookupMember({ email: '', phone: '', code: '' })).toThrow(
      expect.objectContaining({ message: 'Phone, email or code is required' }),
    );
  });

  it('should fire a GET to get groups', async () => {
    await api.getGroups();
    expect(fetchMock).toHaveBeenCalledWith(
      'https://loyalty.oolio.dev/api/v0/organization/test-cafe/members/groups',
      expect.objectContaining({
        method: 'GET',
      }),
    );
  });
});
