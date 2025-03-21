/* eslint-disable react/no-unescaped-entities */
'use client';
import { useState, useEffect, useMemo, useRef, useCallback } from 'react';
import Head from 'next/head';
import styles from '@/styles/home.module.css';
import { getFeedbackAPIs } from '@/helper/client';
import { Attribution, LoadingIndicator } from '@oolio-group/design-ui-react';
import {
  Feedback,
  FeedbackStatus,
  FeedbackStep,
  LocationSetting,
} from '@/types';
import isEqual from 'lodash.isequal';
import { FeedbackHeader } from '@/components/FeedbackHeader';
import { FeedbackActions } from '@/components/FeedbackActions';
import { FeedbackOptions } from '@/components/FeedbackOptions';
import { FeedbackInfo } from '@/components/FeedbackInfo';
import { ReviewScreen } from '@/components/ReviewScreen';
import { stepNavigator } from '@/helper/stepNavigation';

interface HomeProps {
  orderId: string;
  currentFeedbackState: Feedback;
  locationSetting?: LocationSetting;
}

export default function Home({
  currentFeedbackState = {} as Feedback,
  orderId,
  locationSetting,
}: HomeProps) {
  const feedbackAPIs = useMemo(() => getFeedbackAPIs(orderId), [orderId]);
  const [step, setStep] = useState(
    currentFeedbackState.last_pending_step || FeedbackStep.NOT_STARTED,
  );
  const [loading, setLoading] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [feedback, setFeedback] = useState<Feedback>(
    currentFeedbackState || {},
  );
  const [reviewText, setReviewText] = useState('');
  const [selectedTone, setSelectedTone] = useState(1);
  const [error, setIsError] = useState(false);
  const startFeedbackRef = useRef<boolean>(false);

  const [selectionsMaps, setSelectionsMaps] = useState<
    Record<FeedbackStep, string[]>
  >({} as Record<FeedbackStep, string[]>);

  const originalSelectionsMapsRef = useRef<Record<FeedbackStep, string[]>>();
  const isOrderFeedbackCompleted =
    step === FeedbackStep.COMPLETED &&
    feedback?.status === FeedbackStatus.COMPLETED;
  const storeName = feedback?.oom_location_name || 'Oolio';

  const locationSettingEnabled = locationSetting?.enabled;

  const getFeedbackStepData = useCallback(
    (step: FeedbackStep, feedbackData: Feedback) => {
      return (feedbackData.data || []).find(
        feedbackInfo => feedbackInfo?.step == step,
      );
    },
    [],
  );

  const feedbackDataByStep = useMemo(
    () => getFeedbackStepData(step, feedback),
    [feedback, getFeedbackStepData, step],
  );
  const question = feedbackDataByStep?.question;

  useEffect(() => {
    if (step === FeedbackStep.REVIEW && feedback?.review_choices) {
      const defaultReviewText = feedback.review_choices[1]?.MSG || '';
      setReviewText(defaultReviewText);
    }
  }, [feedback.review_choices, step]);

  const hasOptionSelectionsChanged = useMemo(() => {
    return !isEqual(
      selectionsMaps[step],
      originalSelectionsMapsRef.current?.[step],
    );
  }, [selectionsMaps, step]);

  const isValidStep = useCallback(
    (step: FeedbackStep, feedbackData: Feedback) => {
      const feedbackStepData = getFeedbackStepData(step, feedbackData);
      return (
        feedbackStepData?.options?.length && !feedbackStepData?.isStepIgnored
      );
    },
    [getFeedbackStepData],
  );

  const goingNextStep = useCallback(
    (feedbackData?: Feedback) => {
      let nextStep = stepNavigator.getNextStep(step);
      while (
        nextStep &&
        !isValidStep(nextStep, feedbackData || feedback) &&
        nextStep != FeedbackStep.REVIEW
      ) {
        nextStep = stepNavigator.getNextStep(nextStep as FeedbackStep);
      }
      if (nextStep) {
        setStep(nextStep);
      }
    },
    [feedback, isValidStep, step],
  );

  useEffect(() => {
    if (!feedback?.data) return;
    const selectionsMapsByStep = feedback.data.reduce((maps, feedbackInfo) => {
      maps[feedbackInfo.step] = feedbackInfo.selections || [];
      return maps;
    }, {} as Record<FeedbackStep, string[]>);
    setSelectionsMaps(selectionsMapsByStep);
    originalSelectionsMapsRef.current = selectionsMapsByStep;
  }, [feedback?.data]);

  useEffect(() => {
    if (
      currentFeedbackState.status == FeedbackStatus.NOT_STARTED &&
      !startFeedbackRef.current
    ) {
      startFeedbackRef.current = true;
      const fetchFeedback = async () => {
        try {
          setLoading(true);
          const data = await feedbackAPIs.feedbackStart();
          setFeedback(data);
          goingNextStep(data);
          setIsError(false);
        } catch (error) {
          console.error('Error fetching feedback:', error);
          setIsError(true);
        } finally {
          setLoading(false);
        }
      };
      fetchFeedback();
    }
  }, [currentFeedbackState.status, feedbackAPIs, goingNextStep]);

  const selections = useMemo(
    () => selectionsMaps[step] || [],
    [selectionsMaps, step],
  );

  const handleContinue = useCallback(async () => {
    if (!hasOptionSelectionsChanged) {
      goingNextStep();
      return;
    }
    try {
      setLoading(true);
      let data;
      switch (step) {
        case FeedbackStep.START:
          data = await feedbackAPIs.feedbackPositiveChat(selections);
          break;
        case FeedbackStep.POSITIVE_CHAT:
          data = await feedbackAPIs.feedbackNegativeChat(selections);
          break;
        case FeedbackStep.NEGATIVE_CHAT:
          data = await feedbackAPIs.feedbackReview(selections);
          break;
        default:
          throw new Error('Unhandled feedback step');
      }
      setFeedback(data);
      goingNextStep(data);
      setIsError(false);
    } catch (error) {
      console.error('Error during flow handling:', error);
      setIsError(true);
    } finally {
      setLoading(false);
    }
  }, [
    feedbackAPIs,
    goingNextStep,
    hasOptionSelectionsChanged,
    selections,
    step,
  ]);

  const handleBack = useCallback(() => {
    let preStep = stepNavigator.getPreviousStep(step);
    while (
      preStep &&
      preStep != FeedbackStep.START &&
      !isValidStep(preStep, feedback)
    ) {
      preStep = stepNavigator.getPreviousStep(preStep as FeedbackStep);
    }
    if (preStep) {
      setStep(preStep);
    }
  }, [feedback, isValidStep, step]);

  const handleNothing = useCallback(async () => {
    try {
      const isIgnorePositiveSelection = getFeedbackStepData(
        FeedbackStep.POSITIVE_CHAT,
        feedback,
      )?.isStepIgnored;

      if (isIgnorePositiveSelection) {
        setStep(FeedbackStep.NEGATIVE_CHAT);
        return;
      }
      setLoading(true);
      const startStepData = (feedback.data || []).find(
        item => item.step == FeedbackStep.START,
      );
      const allStartOptions = startStepData?.options || [];
      const data = await feedbackAPIs.feedbackNegativeChat(
        allStartOptions,
        true,
      );
      setFeedback(data);
    } catch (error) {
      console.error('Error during Nothing flow:', error);
      setIsError(true);
    } finally {
      setLoading(false);
      setStep(FeedbackStep.NEGATIVE_CHAT);
    }
  }, [feedback, feedbackAPIs, getFeedbackStepData]);

  const handleSubmit = useCallback(async () => {
    setIsSubmitting(true);
    try {
      const data = await feedbackAPIs.feedbackFinish(reviewText);
      setStep(FeedbackStep.FINISH);
      setFeedback(data);
    } catch (error) {
      console.error('Error submitting feedback:', error);
    } finally {
      setIsSubmitting(false);
    }
  }, [feedbackAPIs, reviewText]);

  const showProgressBar = useMemo(() => {
    if (isOrderFeedbackCompleted || !locationSettingEnabled) return false;
    return [
      FeedbackStep.START,
      FeedbackStep.POSITIVE_CHAT,
      FeedbackStep.NEGATIVE_CHAT,
      FeedbackStep.REVIEW,
    ].includes(step);
  }, [isOrderFeedbackCompleted, locationSettingEnabled, step]);

  const showActions = useMemo(() => {
    if (isOrderFeedbackCompleted || !locationSettingEnabled || error)
      return false;
    return step !== FeedbackStep.FINISH;
  }, [error, isOrderFeedbackCompleted, locationSettingEnabled, step]);

  const currentOptions = useMemo(() => {
    const options = feedbackDataByStep?.options || [];
    const selectedOptionSets = new Set(selectionsMaps[step] || []);
    return options.map(value => {
      const isSelected = selectedOptionSets.has(value);
      return {
        value,
        isSelected,
      };
    });
  }, [feedbackDataByStep?.options, selectionsMaps, step]);

  const handleToneChange = useCallback(
    (value: number) => {
      setSelectedTone(value);
      if (feedback.review_choices) {
        const updatedText = feedback.review_choices[value]?.MSG || '';
        setReviewText(updatedText);
      }
    },
    [feedback.review_choices],
  );

  const onCopyAndRedirect = useCallback(() => {
    navigator.clipboard.writeText(reviewText);
    window.location.href = locationSetting?.googleReviewLink || '';
  }, [locationSetting?.googleReviewLink, reviewText]);

  const onSelectOption = useCallback(
    (value: string) => {
      setSelectionsMaps(pre => {
        const selections = [...pre[step]];
        const isExist = selections.includes(value);
        if (isExist) {
          const updatedSelections = selections.filter(
            selection => selection != value,
          );
          return {
            ...pre,
            [step]: updatedSelections,
          };
        }

        selections.push(value);

        return { ...pre, [step]: selections };
      });
    },
    [step],
  );

  const feedbackScore = feedback?.score || '';

  const disableContinueBtn = useMemo(() => {
    return selections.length === 0 && step !== FeedbackStep.REVIEW;
  }, [selections.length, step]);

  const content = useMemo(() => {
    if (!locationSettingEnabled || error) {
      return (
        <FeedbackInfo message="We'd love to hear from you! But, we are currently unable to load our feedback form. Please try again later." />
      );
    }

    if (isOrderFeedbackCompleted) {
      return (
        <FeedbackInfo message="You've already left feedback for this order" />
      );
    }

    if (step === FeedbackStep.FINISH) {
      const shouldShowGoogleReview =
        locationSetting.googleReviewEnabled &&
        locationSetting.googleReviewLink != '' &&
        parseInt(feedbackScore) >= 4;
      return (
        <div>
          <FeedbackInfo
            message={
              <>
                Thank you for your feedback! We'll work on improving
                <br />
                and hope to see you again soon!
              </>
            }
          />
          {shouldShowGoogleReview && (
            <button
              id="btn-continue"
              className={styles.redirectBtn}
              style={{
                backgroundColor: locationSetting.themeColor || 'var(--primary)',
              }}
              onClick={onCopyAndRedirect}
            >
              Copy & Share on Google
            </button>
          )}
        </div>
      );
    }

    if (step === FeedbackStep.REVIEW) {
      return (
        <ReviewScreen
          reviewText={reviewText}
          selectedTone={selectedTone}
          isSubmitting={isSubmitting}
          onReviewTextChange={setReviewText}
          onToneChange={handleToneChange}
        />
      );
    }

    return (
      <FeedbackOptions
        options={currentOptions}
        onSelectOption={onSelectOption}
        question={question as string}
        step={step}
      />
    );
  }, [
    locationSettingEnabled,
    error,
    isOrderFeedbackCompleted,
    step,
    currentOptions,
    onSelectOption,
    question,
    locationSetting?.googleReviewEnabled,
    locationSetting?.googleReviewLink,
    locationSetting?.themeColor,
    feedbackScore,
    onCopyAndRedirect,
    reviewText,
    selectedTone,
    isSubmitting,
    handleToneChange,
  ]);

  return (
    <>
      <Head>
        <title>Oolio Feedback</title>
      </Head>
      <main className={styles.main}>
        <div className={styles.content}>
          <div className={styles.modal}>
            <FeedbackHeader
              step={step}
              storeName={storeName}
              logoUrl={locationSetting?.logoUrl}
              showProgressBar={showProgressBar}
              themeColor={locationSetting?.themeColor}
            />
            {loading ? (
              <div className={styles.loadingContainer}>
                <LoadingIndicator />
              </div>
            ) : (
              <>
                {content}
                {showActions && (
                  <FeedbackActions
                    step={step}
                    loading={isSubmitting}
                    onBack={handleBack}
                    onContinue={handleContinue}
                    onSubmit={handleSubmit}
                    onNothing={handleNothing}
                    themeColor={locationSetting?.themeColor}
                    disabled={disableContinueBtn}
                  />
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
