'use client';
import { useState, useEffect, useMemo, useRef, useCallback } from 'react';
import Image from 'next/image';
import Head from 'next/head';
import { TONES } from '@/constants/tones';
import styles from '@/styles/home.module.css';
import { getFeedbackAPIs } from '@/helper/client';
import {
  ButtonText,
  ProgressBar,
  Attribution,
  InputMultiline,
  LoadingIndicator,
  // Logo,
} from '@oolio-group/design-ui-react';
import {
  FeedbackQuestion,
  FeedbackStatus,
  FeedbackStep,
  HomeProps,
  ReviewResponse,
} from '@/types';

const TOTAL_STEPS = 5;

export default function Home({ orderId, feedbackState }: HomeProps) {
  const [step, setStep] = useState(FeedbackStep.START);
  const [reviewText, setReviewText] = useState('');
  const [selectedTone, setSelectedTone] = useState(1);
  const [loading, setLoading] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [selectedChoices, setSelectedChoices] = useState<string[]>([]);
  const [unselectedChoices, setUnselectedChoices] = useState<string[]>([]);
  const [apiResponse, setApiResponse] = useState<FeedbackQuestion | null>(null);
  const [reviewResponse, setReviewResponse] = useState<ReviewResponse | null>(
    null,
  );
  const [logoUrl, setLogoUrl] = useState<string | null>(null);
  const [isLocationEnabled, setIsLocationEnabled] = useState(false);

  const startFeedbackRef = useRef<boolean>(false);
  const feedbackAPIs = useMemo(() => getFeedbackAPIs(orderId), [orderId]);

  const isOrderFeedbackCompleted =
    feedbackState?.status === FeedbackStatus.COMPLETED ||
    apiResponse?.isFeedbackGiven;

  const storeName = feedbackState?.oom_location_name || 'Oolio';

  useEffect(() => {
    if (startFeedbackRef.current || isOrderFeedbackCompleted) return;
    const fetchFeedback = async () => {
      try {
        setLoading(true);
        startFeedbackRef.current = true;
        const data = await feedbackAPIs.feedbackStart();
        setApiResponse(data);
        setIsLocationEnabled(data.locationEnabled);
        if (data.logo_url) {
          setLogoUrl(data.logo_url);
        }
      } catch (error) {
        console.error('Error fetching feedback:', error);
      } finally {
        setLoading(false);
      }
    };
    fetchFeedback();
  }, [feedbackAPIs, isOrderFeedbackCompleted]);

  const handleContinue = useCallback(async () => {
    try {
      setLoading(true);
      if (step === FeedbackStep.START) {
        // Step 1: Positive Flow
        const remainingChoices =
          apiResponse?.options.filter(tag => !selectedChoices.includes(tag)) ||
          [];
        setUnselectedChoices(remainingChoices);
        const data = await feedbackAPIs.feedbackPositiveChat(selectedChoices);
        setApiResponse(data);
        setStep(FeedbackStep.POSITIVE_CHAT);
      } else if (step === FeedbackStep.POSITIVE_CHAT) {
        // Step 2: Negative Flow
        const data = await feedbackAPIs.feedbackNegativeChat(unselectedChoices);
        setApiResponse(data);
        setStep(FeedbackStep.NEGATIVE_CHAT);
      } else if (step === FeedbackStep.NEGATIVE_CHAT) {
        const data = await feedbackAPIs.feedbackReview(selectedChoices);
        setReviewResponse(data);

        const initialText = data.review_choices[selectedTone]?.MSG || '';
        setReviewText(initialText);
        setStep(FeedbackStep.REVIEW);
      }
    } catch (error) {
      console.error('Error during flow handling:', error);
    } finally {
      setLoading(false);
    }
  }, [
    apiResponse?.options,
    feedbackAPIs,
    selectedChoices,
    selectedTone,
    step,
    unselectedChoices,
  ]);

  const handleNothing = async () => {
    try {
      const data = await feedbackAPIs.feedbackNegativeChat(
        apiResponse?.options || [],
      );
      setApiResponse(data);
      setStep(FeedbackStep.POSITIVE_CHAT);
    } catch (error) {
      console.error('Error during Nothing flow:', error);
    }
  };

  const handleSubmit = async () => {
    setIsSubmitting(true);
    try {
      await feedbackAPIs.feedbackFinish(reviewText);

      setStep(FeedbackStep.FINISH);
    } catch (error) {
      console.error('Error submitting feedback:', error);
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleToneChange = useCallback(
    (value: number) => {
      setSelectedTone(value);
      if (reviewResponse) {
        const updatedText = reviewResponse.review_choices[value]?.MSG || '';
        setReviewText(updatedText);
      }
    },
    [reviewResponse],
  );

  // Render Components
  const renderChoiceButton = useCallback(
    (tag: string, index: number) => (
      <button
        key={index}
        type="button"
        data-step={step}
        data-selected={selectedChoices.includes(tag)}
        onClick={() =>
          setSelectedChoices(prev =>
            prev.includes(tag) ? prev.filter(t => t !== tag) : [...prev, tag],
          )
        }
      >
        {tag}
      </button>
    ),
    [selectedChoices, step],
  );

  const renderToneButton = useCallback(
    ({ label, value }: { label: string; value: number }, index: number) => (
      <button
        key={index}
        disabled={isSubmitting}
        data-selected={value === selectedTone}
        onClick={() => handleToneChange(value)}
      >
        {label}
      </button>
    ),
    [handleToneChange, isSubmitting, selectedTone],
  );

  const renderStepContent = useCallback(() => {
    if (!isLocationEnabled) {
      return (
        <div className={styles.group}>
          <h1>
            We’d love to hear from you! But, we are currently unable to load our
            feedback form. Please try again later.
          </h1>
        </div>
      );
    }
    if (isOrderFeedbackCompleted) {
      return (
        <div className={styles.group}>
          <h1>You`ve already left feedback for this order</h1>
        </div>
      );
    }

    if (step <= FeedbackStep.NEGATIVE_CHAT) {
      return (
        <>
          <h1>{apiResponse?.question}</h1>
          <div className={styles.choices}>
            {apiResponse?.options.map(renderChoiceButton)}
          </div>
        </>
      );
    }

    if (step === FeedbackStep.REVIEW) {
      return (
        <>
          <div className={styles.group}>
            <h1>Select the tone of your review...</h1>
            <div className={styles.tones}>{TONES.map(renderToneButton)}</div>
          </div>
          <div style={{ marginTop: 32 }} className={styles.group}>
            <h1>Did we get your review right?</h1>
            <InputMultiline
              id="preview"
              lines={3}
              disabled={isSubmitting}
              value={reviewText}
              onChange={(e: React.ChangeEvent<HTMLTextAreaElement>) =>
                setReviewText(e.target.value)
              }
            />
          </div>
        </>
      );
    }

    return (
      <div className={styles.group}>
        <h1>
          Thank you for your feedback! Well work on improving
          <br />
          and hope to see you again soon!
        </h1>
      </div>
    );
  }, [
    apiResponse?.options,
    apiResponse?.question,
    isLocationEnabled,
    isOrderFeedbackCompleted,
    isSubmitting,
    renderChoiceButton,
    renderToneButton,
    reviewText,
    step,
  ]);

  // ... rest of the render logic remains the same
  return (
    <>
      <Head>
        <title>Oolio Feedback</title>
      </Head>
      <main className={styles.main}>
        <div className={styles.content}>
          <div className={styles.modal}>
            <div className={styles.header}>
              {logoUrl ? (
                <Image
                  priority
                  loading="eager"
                  width={300}
                  height={70}
                  alt={storeName}
                  src={logoUrl}
                  style={{ objectFit: 'contain' }}
                />
              ) : null}
              <h1>
                {storeName}
                <br />
                <span>Help us improve your experience</span>
              </h1>
              {step !== FeedbackStep.FINISH &&
                !isOrderFeedbackCompleted &&
                isLocationEnabled && (
                  <ProgressBar
                    value={(step / TOTAL_STEPS) * 100}
                    containerStyles={styles.progress}
                  />
                )}
            </div>
            {loading ? (
              <div
                style={{
                  width: 480,
                  height: 254,
                  display: 'grid',
                  placeContent: 'center',
                  backgroundColor: 'var(--elevation1)',
                }}
              >
                <LoadingIndicator />
              </div>
            ) : (
              <>
                <div className={styles.body}>{renderStepContent()}</div>
                {step !== 5 &&
                  !isOrderFeedbackCompleted &&
                  isLocationEnabled && (
                    <div className={styles.actions}>
                      {step <= 3 ? (
                        <ButtonText
                          id="btn-continue"
                          height={50}
                          label="Continue"
                          buttonStyle="primary"
                          loading={loading}
                          onClick={handleContinue}
                        />
                      ) : (
                        <ButtonText
                          id="btn-submit"
                          height={50}
                          loading={isSubmitting}
                          label="Submit Review"
                          buttonStyle="primary"
                          onClick={handleSubmit}
                        />
                      )}
                      {step === FeedbackStep.START && (
                        <ButtonText
                          id="btn-continue"
                          height={50}
                          label="Nothing"
                          disabled={loading}
                          buttonStyle="interface"
                          onClick={handleNothing}
                        />
                      )}
                    </div>
                  )}
              </>
            )}
          </div>
        </div>
        <div className={styles.footer}>
          <Attribution />
        </div>
      </main>
    </>
  );
}
