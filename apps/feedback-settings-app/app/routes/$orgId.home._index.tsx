import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  json,
  MetaFunction,
  useFetcher,
  useLoaderData,
} from '@remix-run/react';
import {
  DateRange,
  Empty,
  Section,
  Select,
  SelectDateRange,
  StatCard,
} from '@oolio-group/design-ui-react';
import styles from '../styles/home.module.css';
import Layout from '../components/Layout/Layout';
import WordCloud, { Options } from 'react-wordcloud';

import { processAuth } from '~/services/authentication.server';
import { SSO_LOGOUT_URL } from '~/config.server';
import { LoaderFunctionArgs } from '@remix-run/node';
import { getLocationsFromOOM } from '~/services/oom.server';
import { loader as feedbacksLoader } from '~/routes/resources.summaries';
import { ORDER_TYPE_OPTIONS } from '~/constants/options';
import { DatePreset } from '~/types/dateRange';
import Loading from '~/components/Loading/Loading';
import { getDateRangePresets } from '~/helpers/dateRangePresets';

const dateRangePreset = [
  {
    label: 'Today',
    value: DatePreset.TODAY,
  },
  {
    label: 'Yesterday',
    value: DatePreset.YESTERDAY,
  },
  {
    label: 'This Week',
    value: DatePreset.THIS_WEEK,
  },
  {
    label: 'Last Week',
    value: DatePreset.LAST_WEEK,
  },
  {
    label: 'This Month',
    value: DatePreset.THIS_MONTH,
  },
  {
    label: 'Last Month',
    value: DatePreset.LAST_MONTH,
  },
  {
    label: 'This Year',
    value: DatePreset.THIS_YEAR,
  },
  {
    label: 'Last Year',
    value: DatePreset.LAST_YEAR,
  },
];

const wcOptions: Partial<Options> = {
  rotations: 2,
  rotationAngles: [-90, 0],
  fontSizes: [14, 42],
};

const positiveOptions = {
  ...wcOptions,
  colors: ['var(--positive)'],
};

const negativeOptions = {
  ...wcOptions,
  colors: ['var(--negative)'],
};

export const meta: MetaFunction = () => {
  return [{ title: 'Home | Oolio Feedback' }];
};

export const loader = async ({ params, request }: LoaderFunctionArgs) => {
  const orgId = params.orgId as string;
  const { user, org } = await processAuth(request, params);
  const oomLocations = await getLocationsFromOOM(orgId);

  return json({
    locations: oomLocations?.data,
    org,
    user,
    logoutUrl: SSO_LOGOUT_URL,
  });
};

export default function Home() {
  const { org, user, logoutUrl, locations } =
    useLoaderData<typeof loader>() || {};

  const [dateRange, setDateRange] = useState<DateRange>({
    start: getDateRangePresets(DatePreset.THIS_MONTH).start,
    end: getDateRangePresets(DatePreset.THIS_MONTH).end,
  });
  const [selectedLocation, setSelectedLocation] = useState('');
  const [orderType, setOrderType] = useState<string>('');

  // Use fetcher for the resource route
  const { data, state, load } = useFetcher<typeof feedbacksLoader>();
  const isLoading = state == 'loading' || state == 'submitting';
  const loadRef = useRef(load);

  const feedbackUrl = useMemo(() => {
    const start = dateRange.start?.getTime();
    const end = dateRange.end?.getTime();
    if (!org?.id || !start || !end) return '';
    return `/resources/summaries?&orgId=${org?.id}&start=${start}&end=${end}&location=${selectedLocation}&orderType=${orderType}`;
  }, [dateRange.end, dateRange.start, orderType, org?.id, selectedLocation]);

  const onChangeDateRange = useCallback((dates: DateRange) => {
    setDateRange(dates);
  }, []);

  const locationOptions = useMemo(() => {
    const oomOptions = (locations || []).map(location => ({
      label: location.name,
      value: location.id,
    }));
    return [{ label: 'All Locations', value: '' }, ...oomOptions];
  }, [locations]);

  const positiveWords = (data?.positive_words || []).map(({ text, value }) => ({
    text,
    value,
  }));

  const negativeWords = (data?.negative_words || []).map(({ text, value }) => ({
    text,
    value,
  }));

  const renderPositiveFeedbacks = useMemo(() => {
    if (positiveWords.length > 0) {
      return <WordCloud options={positiveOptions} words={positiveWords} />;
    }
    return <Empty label="No positive feedback available" />;
  }, [positiveWords]);

  const renderNegativeFeedbacks = useMemo(() => {
    if (negativeWords.length > 0) {
      return <WordCloud options={negativeOptions} words={negativeWords} />;
    }
    return <Empty label="No negative feedback available" />;
  }, [negativeWords]);

  const selectPresets = useCallback((value: string | number) => {
    const { start, end } = getDateRangePresets(value as DatePreset);
    setDateRange({ start, end });
  }, []);

  // Load initial data
  useEffect(() => {
    if (feedbackUrl) {
      loadRef.current(feedbackUrl);
    }
  }, [feedbackUrl]);

  return (
    <Layout title="Home" org={org} user={user} logoutUrl={logoutUrl}>
      <Section id="filter-section" layoutWidth="medium">
        <div className={styles.filters}>
          <SelectDateRange
            id="select-dateRange"
            value={dateRange}
            onChange={onChangeDateRange}
            presets={dateRangePreset}
            onSelectPreset={selectPresets}
          />
          <Select
            id="select-locations"
            value={selectedLocation}
            options={locationOptions}
            onChange={value => setSelectedLocation(value as string)}
          />
          <Select
            id="select-types"
            value={orderType}
            options={ORDER_TYPE_OPTIONS}
            onChange={value => setOrderType(value as string)}
          />
        </div>
      </Section>
      <Section
        id="section-title"
        layoutWidth="medium"
        title="Dashboard"
        subtitle="A brief overview of how your customers have been leaving feedback."
      >
        <Loading width={800} height={150} loading={isLoading}>
          <div className={styles.grid}>
            <StatCard
              id="stat-opened"
              stat={{
                label: 'Opened',
                value: (data?.started || 0).toString(),
              }}
            />
            <StatCard
              id="stat-completed"
              stat={{
                label: 'Completed',
                value: (data?.completed || 0).toString(),
              }}
            />
            <StatCard
              id="stat-npsScore"
              stat={{
                label: 'Avg. NPS Score',
                value: `${(data?.avg_score || 0)?.toFixed(1)} / 5`,
              }}
            />
          </div>
        </Loading>
      </Section>
      <Section
        id="section-wordcloud"
        layoutWidth="medium"
        title="Positive Feedback"
        subtitle="Visual representation of common positive feedback terms."
      >
        <Loading width={800} height={400} loading={isLoading}>
          <div className={styles.canvas}>{renderPositiveFeedbacks}</div>
        </Loading>
      </Section>
      <Section
        id="section-negativeWords"
        layoutWidth="medium"
        title="Negative Feedback"
        subtitle="Visual representation of common negative feedback terms."
      >
        <Loading width={800} height={400} loading={isLoading}>
          <div className={styles.canvas}>{renderNegativeFeedbacks}</div>
        </Loading>
      </Section>
    </Layout>
  );
}
