import { FeedbackStep } from '@/types';

class StepNode {
  step: FeedbackStep;
  next: StepNode | null;
  prev: StepNode | null;

  constructor(step: FeedbackStep) {
    this.step = step;
    this.next = null;
    this.prev = null;
  }
}

class StepNavigator {
  private head: StepNode | null;
  private tail: StepNode | null;
  private stepMap: Map<FeedbackStep, StepNode>;

  constructor() {
    this.head = null;
    this.tail = null;
    this.stepMap = new Map();

    // Initialize the feedback flow
    this.initializeFeedbackFlow();
  }

  private initializeFeedbackFlow(): void {
    // Add nodes in sequence
    this.addNode(FeedbackStep.NOT_STARTED);
    this.addNode(FeedbackStep.START);
    this.addNode(FeedbackStep.POSITIVE_CHAT);
    this.addNode(FeedbackStep.NEGATIVE_CHAT);
    this.addNode(FeedbackStep.REVIEW);
    this.addNode(FeedbackStep.FINISH);
  }

  addNode(step: FeedbackStep): void {
    const newNode = new StepNode(step);

    // Add to map for O(1) lookup
    this.stepMap.set(step, newNode);

    if (!this.head) {
      // First node
      this.head = newNode;
      this.tail = newNode;
      return;
    }

    // Add to end of list
    if (this.tail) {
      newNode.prev = this.tail;
      this.tail.next = newNode;
      this.tail = newNode;
    }
  }

  getNextStep(currentStep: FeedbackStep): FeedbackStep | null {
    const node = this.stepMap.get(currentStep);
    return node?.next?.step ?? null;
  }

  getPreviousStep(currentStep: FeedbackStep): FeedbackStep | null {
    const node = this.stepMap.get(currentStep);
    return node?.prev?.step ?? null;
  }

  isShowBackButton(step: FeedbackStep): boolean {
    return [
      FeedbackStep.POSITIVE_CHAT,
      FeedbackStep.NEGATIVE_CHAT,
      FeedbackStep.REVIEW,
    ].includes(step);
  }

  isShowNothingButton(step: FeedbackStep): boolean {
    return step === FeedbackStep.START;
  }

  isShowSubmitButton(step: FeedbackStep): boolean {
    return step === FeedbackStep.REVIEW;
  }

  getProgressValue(step: FeedbackStep): number {
    const stepValues = {
      [FeedbackStep.NOT_STARTED]: 0,
      [FeedbackStep.START]: 1,
      [FeedbackStep.POSITIVE_CHAT]: 2,
      [FeedbackStep.NEGATIVE_CHAT]: 3,
      [FeedbackStep.REVIEW]: 4,
      [FeedbackStep.FINISH]: 5,
    } as Record<FeedbackStep, number>;
    return (stepValues[step] / 5) * 100;
  }

  // Optional: Add more linked list operations
  clear(): void {
    this.head = null;
    this.tail = null;
    this.stepMap.clear();
  }

  getSteps(): FeedbackStep[] {
    const steps: FeedbackStep[] = [];
    let current = this.head;
    while (current) {
      steps.push(current.step);
      current = current.next;
    }
    return steps;
  }
}

export const stepNavigator = new StepNavigator();
