import { useEffect, useState } from 'react';
import { json, MetaFunction, useLoaderData } from '@remix-run/react';
import {
  LoadingSkeleton,
  Section,
  StatCard,
} from '@oolio-group/design-ui-react';
import styles from '../styles/home.module.css';
import Layout from '../components/Layout/Layout';
import WordCloud, { Options } from 'react-wordcloud';
import { processAuth } from '~/services/authentication.server';
import { SSO_LOGOUT_URL } from '~/config.server';
import { LoaderFunctionArgs } from '@remix-run/node';

export const meta: MetaFunction = () => {
  return [{ title: 'Home | Oolio Feedback' }];
};

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const { org, user } = await processAuth(request);
  return json({ org, user, logoutUrl: SSO_LOGOUT_URL });
};

export default function Home() {
  const { org, user, logoutUrl } = useLoaderData<typeof loader>() || {};
  const [loading, setLoading] = useState(true);
  const [data] = useState({
    avg_score: 0,
    completed: 0,
    started: 0,
    negative_words: [],
    positive_words: [],
  });

  useEffect(() => {
    const fetchData = async () => {
      try {
        // const response = await apiFetch('feedbacksummaries', {
        //   location_id: '4c7d4e82-0357-4351-bfec-0c32c6c41c67',
        //   from: '2024-12-01T00:00:00',
        //   to: '2024-12-21T00:00:00',
        // });
        // setData(response);
      } catch (error) {
        console.error('Error fetching feedback summaries:', error);
      } finally {
        setLoading(false);
      }
    };
    fetchData();
  }, []);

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

  const positiveWords = data.positive_words.map(({ text, value }) => ({
    text,
    value,
  }));

  const negativeWords = data.negative_words.map(({ text, value }) => ({
    text,
    value,
  }));

  return (
    <Layout title="Home" org={org} user={user} logoutUrl={logoutUrl}>
      <Section
        id="section-title"
        layoutWidth="medium"
        title="Dashboard"
        subtitle="A brief overview of how your customers have been leaving feedback."
      >
        <div className={styles.grid}>
          <StatCard
            id="stat-opened"
            stat={{
              label: 'Opened',
              value: data.started.toString(),
            }}
          />
          <StatCard
            id="stat-completed"
            stat={{
              label: 'Completed',
              value: data.completed.toString(),
            }}
          />
          <StatCard
            id="stat-npsScore"
            stat={{
              label: 'Avg. NPS Score',
              value: `${data.avg_score.toFixed(1)} / 5`,
            }}
          />
        </div>
      </Section>
      <Section
        id="section-wordcloud"
        layoutWidth="medium"
        title="Positive Feedback"
        subtitle="Visual representation of common positive feedback terms."
      >
        {loading ? (
          <LoadingSkeleton width={800} height={400} />
        ) : (
          <div className={styles.canvas}>
            <WordCloud options={positiveOptions} words={positiveWords} />
          </div>
        )}
      </Section>
      <Section
        id="section-negativeWords"
        layoutWidth="medium"
        title="Negative Feedback"
        subtitle="Visual representation of common positive feedback terms."
      >
        {loading ? (
          <LoadingSkeleton width={800} height={400} />
        ) : (
          <div className={styles.canvas}>
            <WordCloud options={negativeOptions} words={negativeWords} />
          </div>
        )}
      </Section>
    </Layout>
  );
}
