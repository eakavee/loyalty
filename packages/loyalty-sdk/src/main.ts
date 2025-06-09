import {
  ErrorResponse,
  EstimatedResult,
  MemberBalance,
  Order,
  LoyaltyProgram,
  AvailableRewards,
  EstimatedSnapshot,
  EnrollmentSource,
  Member,
  Activity,
  Pageable,
  EarningRule,
  RewardRule,
  Group,
} from './types';

export class ApiError extends Error {
  constructor(message: string, private errorBody: ErrorResponse) {
    super(message);
  }

  public get body() {
    return this.errorBody;
  }
}

// Use case: a store to dynamically return the latest/refreshed token instead of a static one
export interface TokenStore {
  getToken: () => string;
}

export type LoyaltyApiOptions = {
  baseUrl: string;
  organization: string;
  fetchOptions?: Omit<RequestInit, 'method' | 'body' | 'headers'>;
} & ( // require either token or tokenStore
  | { token: string; tokenStore?: never; authorizationHeader?: never }
  | {
      token?: never;
      tokenStore: TokenStore;
      authorizationHeader?: never;
    }
  | { authorizationHeader: string; token?: never; tokenStore?: never }
);

export type Params = Record<string, string | string[] | undefined>;

const convertToQueryParams = (obj: Params) => {
  let result: Array<string> = [];
  Object.entries(obj).forEach(([key, value]) => {
    if (value == null) {
      // skip null or undefined
      return;
    }
    if (Array.isArray(value)) {
      result = result.concat(
        value.map(val => `${key}=${encodeURIComponent(val)}`),
      );
    } else {
      result = result.concat(`${key}=${encodeURIComponent(value)}`);
    }
  });

  return result.join('&');
};

export class LoyaltyApi {
  private baseUrl: string;
  private organization: string;
  private token?: string;
  private tokenStore?: TokenStore;
  private authorizationHeader?: string;
  private fetchOptions?: Omit<RequestInit, 'method' | 'body' | 'headers'>;
  constructor({
    baseUrl,
    organization,
    token,
    tokenStore,
    authorizationHeader,
    fetchOptions,
  }: LoyaltyApiOptions) {
    this.baseUrl = baseUrl;
    this.organization = organization;
    this.fetchOptions = fetchOptions;
    if (authorizationHeader) {
      this.authorizationHeader = authorizationHeader;
    } else if (tokenStore) {
      this.tokenStore = tokenStore;
    } else {
      this.token = token;
    }
  }

  private buildUrl(pathname: string, params?: Params) {
    const url = new URL(
      [
        this.baseUrl,
        `/organization/${encodeURIComponent(this.organization)}`,
        pathname
          .split('/')
          // encode every part of the subpath
          .map(part => encodeURIComponent(part))
          .join('/'),
      ]
        .join('/')
        .replaceAll(/\/\/*/g, '/'),
    );

    if (params) {
      const urlParams = convertToQueryParams(params);
      return `${url}${urlParams && `?${urlParams}`}`;
    }

    return url.toString();
  }

  private async request<T>(
    path: string,
    method: string = 'GET',
    params?: Params,
    body?: unknown,
  ) {
    let authHeader;
    if (this.authorizationHeader) {
      authHeader = this.authorizationHeader;
    } else if (this.tokenStore) {
      authHeader = `Bearer ${this.tokenStore.getToken()}`;
    } else {
      authHeader = `Bearer ${this.token}`;
    }

    const response = await fetch(this.buildUrl(path, params), {
      ...this.fetchOptions,
      method,
      headers: {
        'Content-Type': 'application/json',
        Authorization: authHeader,
      },
      body: typeof body === 'string' ? body : JSON.stringify(body),
    });
    if (response.ok) {
      return response.json() as Promise<T>;
    }

    const errorBody = await (response.json() as Promise<ErrorResponse>);

    throw new ApiError(response.statusText, errorBody);
  }

  public getMember(memberId: string, locationId?: string) {
    if (!memberId) {
      throw new Error('Member ID is required');
    }
    return this.request<Member>(`/members/${memberId}`, 'GET', { locationId });
  }

  public getMemberBalance(memberId: string, locationId?: string) {
    if (!memberId) {
      throw new Error('Member ID is required');
    }
    return this.request<MemberBalance>(`/members/${memberId}/balance`, 'GET', {
      locationId,
    });
  }

  public getMemberAvailableRewards(memberId: string, locationId?: string) {
    if (!memberId) {
      throw new Error('Member ID is required');
    }
    return this.request<AvailableRewards>(
      `/members/${memberId}/rewards`,
      'GET',
      { locationId },
    );
  }

  public estimateEarningPoints(memberId: string, order: Order) {
    if (!memberId) {
      throw new Error('Member ID is required');
    }
    if (!order || !Object.keys(order).length) {
      throw new Error('Order can not be null or empty');
    }
    return this.request<EstimatedResult>(
      `/members/${memberId}/estimate-points`,
      'POST',
      undefined,
      order,
    );
  }

  public estimateRedemptions(memberId: string, order: Order) {
    if (!memberId) {
      throw new Error('Member ID is required');
    }
    if (!order || !Object.keys(order).length) {
      throw new Error('Order can not be null or empty');
    }
    return this.request<EstimatedResult>(
      `/members/${memberId}/estimate-redemption`,
      'POST',
      undefined,
      order,
    );
  }

  public getLoyaltyProgram() {
    return this.request<LoyaltyProgram>('/program');
  }

  public getEventBaseRewardRules() {
    return this.request<RewardRule[]>('/reward-rule/event-based');
  }

  public estimateSnapshot(
    memberId: string,
    currentBalance: number,
    order: Order,
  ) {
    if (!memberId) {
      throw new Error('Member ID is required');
    }
    if (currentBalance == null) {
      throw new Error('Current Balance is required');
    }
    if (!order || !Object.keys(order).length) {
      throw new Error('Order can not be null or empty');
    }
    return this.request<EstimatedSnapshot>(
      `/members/${memberId}/estimate`,
      'POST',
      undefined,
      {
        currentBalance,
        order,
      },
    );
  }

  public enrollMember(
    memberId: string,
    enroll: boolean,
    source?: EnrollmentSource,
    locationId?: string,
  ) {
    if (!memberId) {
      throw new Error('Member ID is required');
    }
    if (enroll == null) {
      throw new Error('Enrollment flag is required');
    }
    const params: Params = {};
    if (locationId) {
      params.locationId = locationId;
    }
    return this.request<Member>(`/members/${memberId}/enroll`, 'POST', params, {
      enrolled: enroll,
      enrolledThrough: source,
    });
  }

  public getMemberActivity(memberId: string, limit?: number, cursor?: string) {
    if (!memberId) {
      throw new Error('Member ID is required');
    }

    return this.request<Pageable<Activity>>(
      `/members/${memberId}/activities`,
      'GET',
      {
        limit: limit?.toString(),
        cursor,
      },
    );
  }

  public searchMembers(query: string, limit?: number, cursor?: string) {
    return this.request<Pageable<Member>>(`/members/search`, 'GET', {
      query,
      limit: limit?.toString(),
      cursor,
    });
  }

  public lookupMember(params: {
    phone?: string;
    email?: string;
    code?: string;
    locationId?: string;
  }) {
    if (
      !params ||
      (!params.phone && !params.email && !params.code) ||
      (params.phone?.trim() === '' &&
        params.email?.trim() === '' &&
        params.code?.trim() === '')
    ) {
      throw new Error('Phone, email or code is required');
    }
    return this.request<Member>(`/members/lookup`, 'GET', params);
  }

  public createMember(member: Partial<Member>, locationId?: string) {
    if (!member) {
      throw new Error('Member data is required');
    }

    return this.request<Member>(`/members`, 'POST', { locationId }, member);
  }

  public updateMember(
    memberId: string,
    member: Partial<Member>,
    locationId?: string,
  ) {
    if (!memberId) {
      throw new Error('Member ID is required');
    }

    if (!member) {
      throw new Error('Member data is required');
    }

    return this.request<Member>(
      `/members/${memberId}`,
      'PATCH',
      { locationId },
      member,
    );
  }

  public getEarningRules(limit?: number, cursor?: string, locationId?: string) {
    return this.request<Pageable<EarningRule>>(`/earning-rule`, 'GET', {
      limit: limit?.toString(),
      cursor,
      locationId,
    });
  }

  public sendRewardSummary(identifier: string) {
    if (!identifier) {
      throw new Error('Identifier is required');
    }

    return this.request(`/members/reward-summary`, 'POST', {
      identifier,
    });
  }

  public getGroups() {
    return this.request<Group[]>(`/members/groups`, 'GET');
  }
}
