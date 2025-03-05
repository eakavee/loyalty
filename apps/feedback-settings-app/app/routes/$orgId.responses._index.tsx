import { useCallback, useMemo, useState, useEffect, useRef } from 'react';
import { MetaFunction, useFetcher, useLoaderData } from '@remix-run/react';
import {
  DateRange,
  Empty,
  Icon,
  Pagination,
  ProgressBar,
  Search,
  Section,
  SelectDateRange,
  SelectMultiple,
  Select,
  LoadingIndicator,
} from '@oolio-group/design-ui-react';
import styles from '../styles/responses.module.css';
import Layout from '../components/Layout/Layout';
import { ORDER_TYPE_OPTIONS } from '../constants/options';
import { formatDate } from '../helpers';
import { capitalCase } from 'change-case';
import { SidePanel } from '../components/SidePanel/SidePanel';
import { json, LoaderFunctionArgs } from '@remix-run/node';
import { subDays } from 'date-fns';
import { Feedback } from '~/types/feedback';
import { getLocationsFromOOM } from '~/services/oom.server';
import { loader as feedbacksLoader } from '~/routes/resources.feedbacks';
import { processAuth } from '~/services/authentication.server';
import { SSO_LOGOUT_URL } from '~/config.server';
import {
  dateRangePreset,
  getDateRangePresets,
} from '~/helpers/dateRangePresets';
import { DatePreset } from '~/types/dateRange';

export const meta: MetaFunction = () => {
  return [{ title: 'Responses | Oolio Feedback' }];
};

const getDefaultDateRanges = () => ({
  start: subDays(new Date(), 7),
  end: new Date(),
});

const getRatingColor = (score: number) => {
  if (score >= 4) {
    return 'var(--positive)';
  } else if (score >= 3) {
    return 'var(--neutral)';
  } else if (score >= 2) {
    return 'var(--focus)';
  }
  return 'var(--negative)';
};

export const loader = async ({ params, request }: LoaderFunctionArgs) => {
  const orgId = params.orgId as string;
  const { org, user } = await processAuth(request, params);
  const oomLocations = await getLocationsFromOOM(orgId);
  return json({
    locations: oomLocations?.data,
    org,
    user,
    logoutUrl: SSO_LOGOUT_URL,
  });
};

const COLUMN_WIDTHS = 'repeat(2, 160px) 1fr 100px 34px';
const pageSize = 10;

export default function Responses() {
  const { locations, org, user, logoutUrl } = useLoaderData<typeof loader>();
  const [selectedLocation, setSelectedLocation] = useState('');
  const [showModal, setShowModal] = useState(false);
  const [selectedRes, setSelectedRes] = useState<Feedback>();
  const [searchText, setSearchText] = useState('');
  const [orderTypes, setOrderTypes] = useState<string[]>(['']);
  const [currentPage, setCurrentPage] = useState(1);
  const [dateRange, setDateRange] = useState<DateRange>({
    start: getDefaultDateRanges().start,
    end: getDefaultDateRanges().end,
  });

  const locationOptions = useMemo(() => {
    const oomOptions = (locations || []).map(location => ({
      label: location.name,
      value: location.id,
    }));
    return [{ label: 'All Locations', value: '' }, ...oomOptions];
  }, [locations]);

  const locationMaps = useMemo(() => {
    const map = new Map<string, string>();
    locations?.forEach(location => {
      map.set(location.id, location.name);
    });
    return map;
  }, [locations]);

  // Use fetcher for the resource route
  const { data, state, load } = useFetcher<typeof feedbacksLoader>();
  const isLoading = state == 'loading';
  const loadRef = useRef(load);

  const feedbackUrl = useMemo(() => {
    const start = dateRange.start?.getTime();
    const end = dateRange.end?.getTime();
    if (!org?.id || !start || !end) return '';
    return `/resources/feedbacks?&orgId=${org?.id}&start=${start}&end=${end}&location=${selectedLocation}`;
  }, [dateRange.end, dateRange.start, org?.id, selectedLocation]);

  // Load initial data
  useEffect(() => {
    if (feedbackUrl) {
      loadRef.current(feedbackUrl);
    }
  }, [feedbackUrl]);

  // whenever all orderTypes option is selected , need to active the rest of the options
  useEffect(() => {
    const allOrderTypesIncluded = ORDER_TYPE_OPTIONS.every(option =>
      orderTypes.includes(option.value as string),
    );
    if (orderTypes.includes('') && !allOrderTypesIncluded) {
      setOrderTypes(ORDER_TYPE_OPTIONS.map(option => option.value as string));
    }
  }, [orderTypes]);

  const filteredItems = useMemo(() => {
    const feedbacks = data?.feedbacks || [];
    return feedbacks?.filter(feedback => {
      const matchesSearch = feedback.summary
        ?.toLowerCase()
        .includes(searchText.toLowerCase());
      const matchesOrderType =
        orderTypes.length === 0 ||
        orderTypes.includes('') ||
        orderTypes.includes(feedback.order_type);
      return matchesSearch && matchesOrderType;
    });
  }, [data?.feedbacks, orderTypes, searchText]);

  const onChangeDateRange = useCallback((dates: DateRange) => {
    setDateRange(dates);
  }, []);

  const selectPresets = useCallback((value: string | number) => {
    const { start, end } = getDateRangePresets(value as DatePreset);
    setDateRange({ start, end });
  }, []);

  const paginatedFeedbacks = filteredItems.slice(
    (currentPage - 1) * pageSize,
    currentPage * pageSize,
  );

  return (
    <Layout title="Responses" org={org} user={user} logoutUrl={logoutUrl}>
      <Section id="section-responses" layoutWidth="full">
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
          <SelectMultiple
            id="select-types"
            selectedOptions={orderTypes}
            options={ORDER_TYPE_OPTIONS}
            onChange={value => setOrderTypes(value.map(String))}
          />
          <Search
            id="search-responses"
            placeholder="Search summaries..."
            value={searchText}
            onChange={setSearchText}
          />
        </div>
        <div>
          <div
            className={`tableHeader ${styles.header}`}
            style={{ gridTemplateColumns: COLUMN_WIDTHS }}
          >
            <p className="tableHeaderText">Customer</p>
            <p className="tableHeaderText">Type & Location</p>
            <p className="tableHeaderText">Summary</p>
            <p className="tableHeaderText">Score</p>
          </div>

          {isLoading ? (
            <div className={styles.loadingContainer}>
              <LoadingIndicator loading size="small" />
            </div>
          ) : (
            <div
              data-rows={paginatedFeedbacks.length > 0}
              className={styles.body}
            >
              {paginatedFeedbacks.length > 0 ? (
                paginatedFeedbacks.map((feedback: Feedback, i) => {
                  const locationName =
                    locationMaps.get(feedback.oom_location_id) ||
                    feedback.oom_location_name;
                  return (
                    // eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/interactive-supports-focus
                    <div
                      key={`${feedback.feedback_id}-${i}`}
                      className={`tableRow ${styles.row}`}
                      style={{ gridTemplateColumns: COLUMN_WIDTHS }}
                      role="button"
                      onClick={() => {
                        setShowModal(true);
                        setSelectedRes(feedback);
                      }}
                    >
                      <p>
                        {feedback.customer_name || 'Unknown Customer'}
                        <span>{formatDate(feedback.feedback_start)}</span>
                      </p>
                      <p>
                        {capitalCase(feedback.order_type)}
                        <span>{locationName}</span>
                      </p>
                      <p>{feedback.summary || 'No summary available'}</p>
                      <div className={styles.cellScore}>
                        {feedback.score ? (
                          <ProgressBar
                            value={(Number(feedback.score) / 5) * 100}
                            color={getRatingColor(Number(feedback.score))}
                          />
                        ) : (
                          <ProgressBar
                            value={0}
                            color={getRatingColor(Number(feedback.score))}
                          />
                        )}
                      </div>
                      <div className={styles.disclosure}>
                        <Icon name="angle-right" color="var(--disclosure)" />
                      </div>
                    </div>
                  );
                })
              ) : (
                <Empty label="No matching responses found." />
              )}
            </div>
          )}

          {filteredItems.length > 10 && (
            <Pagination
              currentPage={currentPage}
              itemName="Responses"
              pageSize={pageSize}
              dataSize={filteredItems.length}
              onClickPrev={() => setCurrentPage(prev => Math.max(prev - 1, 1))}
              onClickNext={() =>
                setCurrentPage(prev =>
                  Math.min(
                    prev + 1,
                    Math.ceil(filteredItems.length / pageSize),
                  ),
                )
              }
            />
          )}
          <SidePanel
            open={showModal}
            feedback={selectedRes}
            onClose={() => {
              setSelectedRes(null);
              setShowModal(false);
            }}
          />
        </div>
      </Section>
    </Layout>
  );
}
