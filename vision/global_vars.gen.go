// Code generated from Apple documentation. DO NOT EDIT.

package vision

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
)

// uint values.
const (

	// VNCalculateImageAestheticsScoresRequestRevision1 is a value that indicates the first revision for an aesthetics scores request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNCalculateImageAestheticsScoresRequestRevision1
	VNCalculateImageAestheticsScoresRequestRevision1 uint = 1

	// VNClassifyImageRequestRevision1 is a constant for specifying the first revision of the image-classification request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNClassifyImageRequestRevision1
	VNClassifyImageRequestRevision1 uint = 1

	// VNClassifyImageRequestRevision2 is a value that indicates the second revision for an image-classification request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNClassifyImageRequestRevision2
	VNClassifyImageRequestRevision2 uint = 2

	// VNCoreMLRequestRevision1 is a constant for specifying revision 1 of a Core ML request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNCoreMLRequestRevision1
	VNCoreMLRequestRevision1 uint = 1

	// VNDetectAnimalBodyPoseRequestRevision1 is a value that indicates the first revision for an animal body-pose request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectAnimalBodyPoseRequestRevision1
	VNDetectAnimalBodyPoseRequestRevision1 uint = 1

	// VNDetectBarcodesRequestRevision3 is a constant for specifying revision 3 of the barcode detection request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectBarcodesRequestRevision3
	VNDetectBarcodesRequestRevision3 uint = 3

	// VNDetectBarcodesRequestRevision4 is a value that indicates the fourth revision for a barcode request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectBarcodesRequestRevision4
	VNDetectBarcodesRequestRevision4 uint = 4

	// VNDetectContourRequestRevision1 is a constant for specifying revision 1 of the contours detection request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectContourRequestRevision1
	VNDetectContourRequestRevision1 uint = 1

	// VNDetectDocumentSegmentationRequestRevision1 is a constant for specifying revision 1 of the document segmentation request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectDocumentSegmentationRequestRevision1
	VNDetectDocumentSegmentationRequestRevision1 uint = 1

	// VNDetectFaceCaptureQualityRequestRevision1 is a constant for specifying revision 1 of the face capture detection request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectFaceCaptureQualityRequestRevision1
	VNDetectFaceCaptureQualityRequestRevision1 uint = 1

	// VNDetectFaceCaptureQualityRequestRevision2 is revision 2 of the request algorithm.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectFaceCaptureQualityRequestRevision2
	VNDetectFaceCaptureQualityRequestRevision2 uint = 2

	// VNDetectFaceCaptureQualityRequestRevision3 is a value that indicates the third revision for a face capture-quality request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectFaceCaptureQualityRequestRevision3
	VNDetectFaceCaptureQualityRequestRevision3 uint = 3

	// VNDetectFaceLandmarksRequestRevision2 is a constant for specifying revision 2 of the face landmarks detection request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectFaceLandmarksRequestRevision2
	VNDetectFaceLandmarksRequestRevision2 uint = 2

	// VNDetectFaceLandmarksRequestRevision3 is a constant for specifying revision 3 of the face landmarks detection request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectFaceLandmarksRequestRevision3
	VNDetectFaceLandmarksRequestRevision3 uint = 3

	// VNDetectFaceRectanglesRequestRevision2 is a constant for specifying revision 2 of the face rectangles detection request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectFaceRectanglesRequestRevision2
	VNDetectFaceRectanglesRequestRevision2 uint = 2

	// VNDetectFaceRectanglesRequestRevision3 is a constant for specifying revision 3 of the face rectangles detection request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectFaceRectanglesRequestRevision3
	VNDetectFaceRectanglesRequestRevision3 uint = 3

	// VNDetectHorizonRequestRevision1 is a constant for specifying revision 1 of the horizon detection request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectHorizonRequestRevision1
	VNDetectHorizonRequestRevision1 uint = 1

	// VNDetectHumanBodyPose3DRequestRevision1 is a value that indicates the first revision for a human 3D body pose request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectHumanBodyPose3DRequestRevision1
	VNDetectHumanBodyPose3DRequestRevision1 uint = 1

	// VNDetectHumanBodyPoseRequestRevision1 is a constant for specifying revision 1 of the body pose detection request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectHumanBodyPoseRequestRevision1
	VNDetectHumanBodyPoseRequestRevision1 uint = 1

	// VNDetectHumanHandPoseRequestRevision1 is a constant for specifying revision 1 of the hand pose detection request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectHumanHandPoseRequestRevision1
	VNDetectHumanHandPoseRequestRevision1 uint = 1

	// VNDetectHumanRectanglesRequestRevision1 is a constant for specifying revision 1 of the human rectangles detection request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectHumanRectanglesRequestRevision1
	VNDetectHumanRectanglesRequestRevision1 uint = 1

	// VNDetectHumanRectanglesRequestRevision2 is a constant for specifying revision 2 of the human rectangles detection request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectHumanRectanglesRequestRevision2
	VNDetectHumanRectanglesRequestRevision2 uint = 2

	// VNDetectRectanglesRequestRevision1 is a constant for specifying revision 1 of the rectangle detection request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectRectanglesRequestRevision1
	VNDetectRectanglesRequestRevision1 uint = 1

	// VNDetectTextRectanglesRequestRevision1 is a constant for specifying revision 1 of the text rectangles detection request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectTextRectanglesRequestRevision1
	VNDetectTextRectanglesRequestRevision1 uint = 1

	// VNDetectTrajectoriesRequestRevision1 is a constant for specifying revision 1 of the trajectories detection request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectTrajectoriesRequestRevision1
	VNDetectTrajectoriesRequestRevision1 uint = 1

	// VNGenerateAttentionBasedSaliencyImageRequestRevision1 is a constant for specifying revision 1 of the image saliency request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNGenerateAttentionBasedSaliencyImageRequestRevision1
	VNGenerateAttentionBasedSaliencyImageRequestRevision1 uint = 1

	// VNGenerateAttentionBasedSaliencyImageRequestRevision2 is a value that indicates the second revision for an attention-saliency image request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNGenerateAttentionBasedSaliencyImageRequestRevision2
	VNGenerateAttentionBasedSaliencyImageRequestRevision2 uint = 2

	// VNGenerateForegroundInstanceMaskRequestRevision1 is a constant for specifying the first revision of the foreground instance mask request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNGenerateForegroundInstanceMaskRequestRevision1
	VNGenerateForegroundInstanceMaskRequestRevision1 uint = 1

	// VNGenerateImageFeaturePrintRequestRevision1 is a constant for specifying the first revision of the feature-print request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNGenerateImageFeaturePrintRequestRevision1
	VNGenerateImageFeaturePrintRequestRevision1 uint = 1

	// VNGenerateImageFeaturePrintRequestRevision2 is a value that indicates the second revision for a feature-print request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNGenerateImageFeaturePrintRequestRevision2
	VNGenerateImageFeaturePrintRequestRevision2 uint = 2

	// VNGenerateObjectnessBasedSaliencyImageRequestRevision1 is a constant for specifying revision 1 of the image saliency request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNGenerateObjectnessBasedSaliencyImageRequestRevision1
	VNGenerateObjectnessBasedSaliencyImageRequestRevision1 uint = 1

	// VNGenerateObjectnessBasedSaliencyImageRequestRevision2 is a value that indicates the second revision for an image-classification request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNGenerateObjectnessBasedSaliencyImageRequestRevision2
	VNGenerateObjectnessBasedSaliencyImageRequestRevision2 uint = 2

	// VNGenerateOpticalFlowRequestRevision1 is a constant for specifying revision 1 of the optical flow generation request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNGenerateOpticalFlowRequestRevision1
	VNGenerateOpticalFlowRequestRevision1 uint = 1

	// VNGenerateOpticalFlowRequestRevision2 is a constant for specifying revision 2 of the optical flow generation request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNGenerateOpticalFlowRequestRevision2
	VNGenerateOpticalFlowRequestRevision2 uint = 2

	// VNGeneratePersonInstanceMaskRequestRevision1 is a constant for specifying revision 1 of the person instance mask request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNGeneratePersonInstanceMaskRequestRevision1
	VNGeneratePersonInstanceMaskRequestRevision1 uint = 1

	// VNGeneratePersonSegmentationRequestRevision1 is a constant for specifying revision 1 of the person segmentation generation request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNGeneratePersonSegmentationRequestRevision1
	VNGeneratePersonSegmentationRequestRevision1 uint = 1

	// VNHomographicImageRegistrationRequestRevision1 is a constant for specifying revision 1 of the homographic image registration request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNHomographicImageRegistrationRequestRevision1
	VNHomographicImageRegistrationRequestRevision1 uint = 1

	// VNRecognizeAnimalsRequestRevision1 is a constant for specifying revision 1 of the animal recognition request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizeAnimalsRequestRevision1
	VNRecognizeAnimalsRequestRevision1 uint = 1

	// VNRecognizeAnimalsRequestRevision2 is a constant for specifying revision 2 of the animal recognition request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizeAnimalsRequestRevision2
	VNRecognizeAnimalsRequestRevision2 uint = 2

	// VNRecognizeTextRequestRevision3 is a constant for specifying revision 3 of the text recognition request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizeTextRequestRevision3
	VNRecognizeTextRequestRevision3 uint = 3

	// VNRequestRevisionUnspecified is a constant for specifying an unspecified request revision.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRequestRevisionUnspecified
	VNRequestRevisionUnspecified uint = 0

	// VNTrackHomographicImageRegistrationRequestRevision1 is a value that indicates the first revision for a homographic image-registration request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNTrackHomographicImageRegistrationRequestRevision1
	VNTrackHomographicImageRegistrationRequestRevision1 uint = 1

	// VNTrackObjectRequestRevision1 is a constant for specifying revision 1 of the object tracking request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNTrackObjectRequestRevision1
	VNTrackObjectRequestRevision1 uint = 1

	// VNTrackObjectRequestRevision2 is a constant for specifying revision 2 of the object tracking request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNTrackObjectRequestRevision2
	VNTrackObjectRequestRevision2 uint = 2

	// VNTrackOpticalFlowRequestRevision1 is a value that indicates the first revision for an optial-flow request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNTrackOpticalFlowRequestRevision1
	VNTrackOpticalFlowRequestRevision1 uint = 1

	// VNTrackRectangleRequestRevision1 is a constant for specifying revision 1 of the rectangling tracking request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNTrackRectangleRequestRevision1
	VNTrackRectangleRequestRevision1 uint = 1

	// VNTrackTranslationalImageRegistrationRequestRevision1 is a value that indicates the first revision for a translational image-registration request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNTrackTranslationalImageRegistrationRequestRevision1
	VNTrackTranslationalImageRegistrationRequestRevision1 uint = 1

	// VNTranslationalImageRegistrationRequestRevision1 is a constant for specifying revision 1 of the translational image registration request.
	//
	// See: https://developer.apple.com/documentation/Vision/VNTranslationalImageRegistrationRequestRevision1
	VNTranslationalImageRegistrationRequestRevision1 uint = 1
)

// Deprecated uint values.
const (

	// VNDetectBarcodesRequestRevision1 is a constant for specifying revision 1 of the barcode detection request.
	//
	// Deprecated: Deprecated since macOS 14.0. Use [VNDetectBarcodesRequestRevision3](<https://developer.apple.com/documentation/Vision/VNDetectBarcodesRequestRevision3>) instead.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectBarcodesRequestRevision1
	VNDetectBarcodesRequestRevision1 uint = 1

	// VNDetectBarcodesRequestRevision2 is a constant for specifying revision 2 of the barcode detection request.
	//
	// Deprecated: Deprecated since macOS 15.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectBarcodesRequestRevision2
	VNDetectBarcodesRequestRevision2 uint = 2

	// VNDetectFaceLandmarksRequestRevision1 is a constant for specifying revision 1 of the face landmarks detection request.
	//
	// Deprecated: Deprecated since macOS 13.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectFaceLandmarksRequestRevision1
	VNDetectFaceLandmarksRequestRevision1 uint = 1

	// VNDetectFaceRectanglesRequestRevision1 is a constant for specifying revision 1 of the face rectangles detection request.
	//
	// Deprecated: Deprecated since macOS 13.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNDetectFaceRectanglesRequestRevision1
	VNDetectFaceRectanglesRequestRevision1 uint = 1

	// VNRecognizeTextRequestRevision1 is a constant for specifying revision 1 of the text recognition request.
	//
	// Deprecated: Deprecated since macOS 15.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizeTextRequestRevision1
	VNRecognizeTextRequestRevision1 uint = 1

	// VNRecognizeTextRequestRevision2 is a constant for specifying revision 2 of the text recognition request.
	//
	// Deprecated: Deprecated since macOS 15.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizeTextRequestRevision2
	VNRecognizeTextRequestRevision2 uint = 2
)

var ()

var ()

var ()

var ()

var (
	// VNBodyLandmarkKeyLeftAnkle is the left ankle.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyLeftAnkle
	VNBodyLandmarkKeyLeftAnkle VNRecognizedPointKey
	// VNBodyLandmarkKeyLeftEar is the left ear.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyLeftEar
	VNBodyLandmarkKeyLeftEar VNRecognizedPointKey
	// VNBodyLandmarkKeyLeftElbow is the left elbow.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyLeftElbow
	VNBodyLandmarkKeyLeftElbow VNRecognizedPointKey
	// VNBodyLandmarkKeyLeftEye is the left eye.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyLeftEye
	VNBodyLandmarkKeyLeftEye VNRecognizedPointKey
	// VNBodyLandmarkKeyLeftHip is the left hip.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyLeftHip
	VNBodyLandmarkKeyLeftHip VNRecognizedPointKey
	// VNBodyLandmarkKeyLeftKnee is the left knee.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyLeftKnee
	VNBodyLandmarkKeyLeftKnee VNRecognizedPointKey
	// VNBodyLandmarkKeyLeftShoulder is the left shoulder.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyLeftShoulder
	VNBodyLandmarkKeyLeftShoulder VNRecognizedPointKey
	// VNBodyLandmarkKeyLeftWrist is the left wrist.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyLeftWrist
	VNBodyLandmarkKeyLeftWrist VNRecognizedPointKey
	// VNBodyLandmarkKeyNeck is the center point of the neck.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyNeck
	VNBodyLandmarkKeyNeck VNRecognizedPointKey
	// VNBodyLandmarkKeyNose is the nose.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyNose
	VNBodyLandmarkKeyNose VNRecognizedPointKey
	// VNBodyLandmarkKeyRightAnkle is the right ankle.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyRightAnkle
	VNBodyLandmarkKeyRightAnkle VNRecognizedPointKey
	// VNBodyLandmarkKeyRightEar is the right ear.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyRightEar
	VNBodyLandmarkKeyRightEar VNRecognizedPointKey
	// VNBodyLandmarkKeyRightElbow is the right elbow.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyRightElbow
	VNBodyLandmarkKeyRightElbow VNRecognizedPointKey
	// VNBodyLandmarkKeyRightEye is the right eye.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyRightEye
	VNBodyLandmarkKeyRightEye VNRecognizedPointKey
	// VNBodyLandmarkKeyRightHip is the right hip.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyRightHip
	VNBodyLandmarkKeyRightHip VNRecognizedPointKey
	// VNBodyLandmarkKeyRightKnee is the right knee.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyRightKnee
	VNBodyLandmarkKeyRightKnee VNRecognizedPointKey
	// VNBodyLandmarkKeyRightShoulder is the right shoulder.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyRightShoulder
	VNBodyLandmarkKeyRightShoulder VNRecognizedPointKey
	// VNBodyLandmarkKeyRightWrist is the right wrist.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyRightWrist
	VNBodyLandmarkKeyRightWrist VNRecognizedPointKey
	// VNBodyLandmarkKeyRoot is the center point of the waist.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointKey/bodyLandmarkKeyRoot
	VNBodyLandmarkKeyRoot VNRecognizedPointKey
)

var (
	// VNBodyLandmarkRegionKeyFace is a group key identifying the face, which includes the eyes, ears, and nose.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointGroupKey/bodyLandmarkRegionKeyFace
	VNBodyLandmarkRegionKeyFace VNRecognizedPointGroupKey
	// VNBodyLandmarkRegionKeyLeftArm is a group key identifying the landmarks of the left arm.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointGroupKey/bodyLandmarkRegionKeyLeftArm
	VNBodyLandmarkRegionKeyLeftArm VNRecognizedPointGroupKey
	// VNBodyLandmarkRegionKeyLeftLeg is a group key identifying the landmarks of the left leg.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointGroupKey/bodyLandmarkRegionKeyLeftLeg
	VNBodyLandmarkRegionKeyLeftLeg VNRecognizedPointGroupKey
	// VNBodyLandmarkRegionKeyRightArm is a group key identifying the landmarks of the right arm.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointGroupKey/bodyLandmarkRegionKeyRightArm
	VNBodyLandmarkRegionKeyRightArm VNRecognizedPointGroupKey
	// VNBodyLandmarkRegionKeyRightLeg is a group key identifying the landmarks of the right leg.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointGroupKey/bodyLandmarkRegionKeyRightLeg
	VNBodyLandmarkRegionKeyRightLeg VNRecognizedPointGroupKey
	// VNBodyLandmarkRegionKeyTorso is a group key identifying the torso, which includes the neck, shoulders, hips, and root.
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointGroupKey/bodyLandmarkRegionKeyTorso
	VNBodyLandmarkRegionKeyTorso VNRecognizedPointGroupKey
	// VNRecognizedPoint3DGroupKeyAll is a group key identifying all three-dimensional landmarks.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointGroupKey/point3DGroupKeyAll
	VNRecognizedPoint3DGroupKeyAll VNRecognizedPointGroupKey
	// VNRecognizedPointGroupKeyAll is a group key identifying all landmarks.
	//
	// See: https://developer.apple.com/documentation/Vision/VNRecognizedPointGroupKey/all
	VNRecognizedPointGroupKeyAll VNRecognizedPointGroupKey
)

var ()

var (
	// VNErrorDomain is the domain of errors that the framework generates.
	//
	// See: https://developer.apple.com/documentation/Vision/VNErrorDomain
	VNErrorDomain string
)

var ()

var ()

var ()

var ()

var ()

var ()

var ()

var (
	// VNNormalizedIdentityRect is a normalized identity rectangle with an origin of zero and unit length and width.
	//
	// See: https://developer.apple.com/documentation/Vision/VNNormalizedIdentityRect
	VNNormalizedIdentityRect corefoundation.CGRect
)

var ()

var (
	// VNVisionVersionNumber is the current version number of the Vision framework.
	//
	// See: https://developer.apple.com/documentation/Vision/VNVisionVersionNumber
	VNVisionVersionNumber float64
)

func init() {
	if frameworkHandle == 0 {
		return
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameLeftBackElbow"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.LeftBackElbow = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameLeftBackKnee"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.LeftBackKnee = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameLeftBackPaw"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.LeftBackPaw = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameLeftEarBottom"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.LeftEarBottom = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameLeftEarMiddle"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.LeftEarMiddle = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameLeftEarTop"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.LeftEarTop = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameLeftEye"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.LeftEye = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameLeftFrontElbow"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.LeftFrontElbow = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameLeftFrontKnee"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.LeftFrontKnee = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameLeftFrontPaw"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.LeftFrontPaw = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameNeck"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.Neck = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameNose"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.Nose = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameRightBackElbow"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.RightBackElbow = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameRightBackKnee"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.RightBackKnee = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameRightBackPaw"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.RightBackPaw = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameRightEarBottom"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.RightEarBottom = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameRightEarMiddle"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.RightEarMiddle = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameRightEarTop"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.RightEarTop = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameRightEye"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.RightEye = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameRightFrontElbow"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.RightFrontElbow = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameRightFrontKnee"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.RightFrontKnee = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameRightFrontPaw"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.RightFrontPaw = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameTailBottom"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.TailBottom = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameTailMiddle"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.TailMiddle = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointNameTailTop"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointNames.TailTop = objc.ValueAt[VNAnimalBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointsGroupNameAll"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointsGroupNames.All = objc.ValueAt[VNAnimalBodyPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointsGroupNameForelegs"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointsGroupNames.Forelegs = objc.ValueAt[VNAnimalBodyPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointsGroupNameHead"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointsGroupNames.Head = objc.ValueAt[VNAnimalBodyPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointsGroupNameHindlegs"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointsGroupNames.Hindlegs = objc.ValueAt[VNAnimalBodyPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointsGroupNameTail"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointsGroupNames.Tail = objc.ValueAt[VNAnimalBodyPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalBodyPoseObservationJointsGroupNameTrunk"); err == nil && ptr != 0 {
		VNAnimalBodyPoseObservationJointsGroupNames.Trunk = objc.ValueAt[VNAnimalBodyPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalIdentifierCat"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNAnimalIdentifiers.Cat = VNAnimalIdentifier(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNAnimalIdentifierDog"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNAnimalIdentifiers.Dog = VNAnimalIdentifier(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyAztec"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.Aztec = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyCodabar"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.Codabar = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyCode128"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.Code128 = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyCode39"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.Code39 = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyCode39Checksum"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.Code39Checksum = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyCode39FullASCII"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.Code39FullASCII = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyCode39FullASCIIChecksum"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.Code39FullASCIIChecksum = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyCode93"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.Code93 = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyCode93i"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.Code93i = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyDataMatrix"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.DataMatrix = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyEAN13"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.EAN13 = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyEAN8"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.EAN8 = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyGS1DataBar"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.GS1DataBar = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyGS1DataBarExpanded"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.GS1DataBarExpanded = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyGS1DataBarLimited"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.GS1DataBarLimited = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyI2of5"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.I2of5 = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyI2of5Checksum"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.I2of5Checksum = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyITF14"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.ITF14 = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyMSIPlessey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.MSIPlessey = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyMicroPDF417"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.MicroPDF417 = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyMicroQR"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.MicroQR = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyPDF417"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.PDF417 = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyQR"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.QR = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBarcodeSymbologyUPCE"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBarcodeSymbologys.UPCE = VNBarcodeSymbology(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyLeftAnkle"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyLeftAnkle = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyLeftEar"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyLeftEar = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyLeftElbow"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyLeftElbow = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyLeftEye"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyLeftEye = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyLeftHip"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyLeftHip = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyLeftKnee"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyLeftKnee = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyLeftShoulder"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyLeftShoulder = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyLeftWrist"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyLeftWrist = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyNeck"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyNeck = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyNose"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyNose = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyRightAnkle"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyRightAnkle = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyRightEar"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyRightEar = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyRightElbow"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyRightElbow = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyRightEye"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyRightEye = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyRightHip"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyRightHip = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyRightKnee"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyRightKnee = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyRightShoulder"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyRightShoulder = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyRightWrist"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyRightWrist = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkKeyRoot"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkKeyRoot = VNRecognizedPointKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkRegionKeyFace"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkRegionKeyFace = VNRecognizedPointGroupKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkRegionKeyLeftArm"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkRegionKeyLeftArm = VNRecognizedPointGroupKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkRegionKeyLeftLeg"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkRegionKeyLeftLeg = VNRecognizedPointGroupKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkRegionKeyRightArm"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkRegionKeyRightArm = VNRecognizedPointGroupKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkRegionKeyRightLeg"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkRegionKeyRightLeg = VNRecognizedPointGroupKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNBodyLandmarkRegionKeyTorso"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNBodyLandmarkRegionKeyTorso = VNRecognizedPointGroupKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNComputeStageMain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNComputeStages.Main = VNComputeStage(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNComputeStagePostProcessing"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNComputeStages.PostProcessing = VNComputeStage(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNErrorDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNErrorDomain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameCenterHead"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.CenterHead = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameCenterShoulder"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.CenterShoulder = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameLeftAnkle"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.LeftAnkle = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameLeftElbow"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.LeftElbow = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameLeftHip"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.LeftHip = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameLeftKnee"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.LeftKnee = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameLeftShoulder"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.LeftShoulder = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameLeftWrist"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.LeftWrist = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameRightAnkle"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.RightAnkle = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameRightElbow"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.RightElbow = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameRightHip"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.RightHip = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameRightKnee"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.RightKnee = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameRightShoulder"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.RightShoulder = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameRightWrist"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.RightWrist = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameRoot"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.Root = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameSpine"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.Spine = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointNameTopHead"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointNames.TopHead = objc.ValueAt[VNHumanBodyPose3DObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointsGroupNameAll"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointsGroupNames.All = objc.ValueAt[VNHumanBodyPose3DObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointsGroupNameHead"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointsGroupNames.Head = objc.ValueAt[VNHumanBodyPose3DObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointsGroupNameLeftArm"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointsGroupNames.LeftArm = objc.ValueAt[VNHumanBodyPose3DObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointsGroupNameLeftLeg"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointsGroupNames.LeftLeg = objc.ValueAt[VNHumanBodyPose3DObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointsGroupNameRightArm"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointsGroupNames.RightArm = objc.ValueAt[VNHumanBodyPose3DObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointsGroupNameRightLeg"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointsGroupNames.RightLeg = objc.ValueAt[VNHumanBodyPose3DObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPose3DObservationJointsGroupNameTorso"); err == nil && ptr != 0 {
		VNHumanBodyPose3DObservationJointsGroupNames.Torso = objc.ValueAt[VNHumanBodyPose3DObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameLeftAnkle"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.LeftAnkle = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameLeftEar"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.LeftEar = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameLeftElbow"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.LeftElbow = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameLeftEye"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.LeftEye = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameLeftHip"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.LeftHip = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameLeftKnee"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.LeftKnee = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameLeftShoulder"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.LeftShoulder = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameLeftWrist"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.LeftWrist = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameNeck"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.Neck = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameNose"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.Nose = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameRightAnkle"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.RightAnkle = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameRightEar"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.RightEar = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameRightElbow"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.RightElbow = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameRightEye"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.RightEye = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameRightHip"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.RightHip = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameRightKnee"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.RightKnee = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameRightShoulder"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.RightShoulder = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameRightWrist"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.RightWrist = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointNameRoot"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointNames.Root = objc.ValueAt[VNHumanBodyPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointsGroupNameAll"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointsGroupNames.All = objc.ValueAt[VNHumanBodyPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointsGroupNameFace"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointsGroupNames.Face = objc.ValueAt[VNHumanBodyPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointsGroupNameLeftArm"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointsGroupNames.LeftArm = objc.ValueAt[VNHumanBodyPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointsGroupNameLeftLeg"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointsGroupNames.LeftLeg = objc.ValueAt[VNHumanBodyPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointsGroupNameRightArm"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointsGroupNames.RightArm = objc.ValueAt[VNHumanBodyPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointsGroupNameRightLeg"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointsGroupNames.RightLeg = objc.ValueAt[VNHumanBodyPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanBodyPoseObservationJointsGroupNameTorso"); err == nil && ptr != 0 {
		VNHumanBodyPoseObservationJointsGroupNames.Torso = objc.ValueAt[VNHumanBodyPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameIndexDIP"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.IndexDIP = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameIndexMCP"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.IndexMCP = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameIndexPIP"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.IndexPIP = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameIndexTip"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.IndexTip = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameLittleDIP"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.LittleDIP = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameLittleMCP"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.LittleMCP = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameLittlePIP"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.LittlePIP = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameLittleTip"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.LittleTip = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameMiddleDIP"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.MiddleDIP = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameMiddleMCP"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.MiddleMCP = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameMiddlePIP"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.MiddlePIP = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameMiddleTip"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.MiddleTip = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameRingDIP"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.RingDIP = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameRingMCP"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.RingMCP = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameRingPIP"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.RingPIP = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameRingTip"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.RingTip = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameThumbCMC"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.ThumbCMC = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameThumbIP"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.ThumbIP = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameThumbMP"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.ThumbMP = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameThumbTip"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.ThumbTip = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointNameWrist"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointNames.Wrist = objc.ValueAt[VNHumanHandPoseObservationJointName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointsGroupNameAll"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointsGroupNames.All = objc.ValueAt[VNHumanHandPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointsGroupNameIndexFinger"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointsGroupNames.IndexFinger = objc.ValueAt[VNHumanHandPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointsGroupNameLittleFinger"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointsGroupNames.LittleFinger = objc.ValueAt[VNHumanHandPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointsGroupNameMiddleFinger"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointsGroupNames.MiddleFinger = objc.ValueAt[VNHumanHandPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointsGroupNameRingFinger"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointsGroupNames.RingFinger = objc.ValueAt[VNHumanHandPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNHumanHandPoseObservationJointsGroupNameThumb"); err == nil && ptr != 0 {
		VNHumanHandPoseObservationJointsGroupNames.Thumb = objc.ValueAt[VNHumanHandPoseObservationJointsGroupName](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNImageOptionCIContext"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNImageOptions.CIContext = VNImageOption(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNImageOptionCameraIntrinsics"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNImageOptions.CameraIntrinsics = VNImageOption(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNImageOptionProperties"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNImageOptions.Properties = VNImageOption(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNNormalizedIdentityRect"); err == nil && ptr != 0 {
		VNNormalizedIdentityRect = objc.ValueAt[corefoundation.CGRect](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNRecognizedPoint3DGroupKeyAll"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNRecognizedPoint3DGroupKeyAll = VNRecognizedPointGroupKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNRecognizedPointGroupKeyAll"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNRecognizedPointGroupKeyAll = VNRecognizedPointGroupKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNVideoProcessingOptionFrameCadence"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNVideoProcessingOptions.FrameCadence = VNVideoProcessingOption(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNVideoProcessingOptionTimeInterval"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				VNVideoProcessingOptions.TimeInterval = VNVideoProcessingOption(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "VNVisionVersionNumber"); err == nil && ptr != 0 {
		VNVisionVersionNumber = objc.ValueAt[float64](ptr)
	}

}

// VNAnimalBodyPoseObservationJointNames provides typed accessors for [VNAnimalBodyPoseObservationJointName] constants.
var VNAnimalBodyPoseObservationJointNames struct {
	// LeftBackElbow: A joint name that represents the back of the left elbow.
	LeftBackElbow VNAnimalBodyPoseObservationJointName
	// LeftBackKnee: A joint name that represents the back of the left knee.
	LeftBackKnee VNAnimalBodyPoseObservationJointName
	// LeftBackPaw: A joint name that represents the back of the left paw.
	LeftBackPaw VNAnimalBodyPoseObservationJointName
	// LeftEarBottom: A joint name that represents the bottom of the left ear.
	LeftEarBottom VNAnimalBodyPoseObservationJointName
	// LeftEarMiddle: A joint name that represents the middle of the left ear.
	LeftEarMiddle VNAnimalBodyPoseObservationJointName
	// LeftEarTop: A joint name that represents the top of the left ear.
	LeftEarTop VNAnimalBodyPoseObservationJointName
	// LeftEye: A joint name that represents the left eye.
	LeftEye VNAnimalBodyPoseObservationJointName
	// LeftFrontElbow: A joint name that represents the front of the left elbow.
	LeftFrontElbow VNAnimalBodyPoseObservationJointName
	// LeftFrontKnee: A joint name that represents the front of the left knee.
	LeftFrontKnee VNAnimalBodyPoseObservationJointName
	// LeftFrontPaw: A joint name that represents the front of the left paw.
	LeftFrontPaw VNAnimalBodyPoseObservationJointName
	// Neck: A joint name that represents the neck.
	Neck VNAnimalBodyPoseObservationJointName
	// Nose: A joint name that represents the nose.
	Nose VNAnimalBodyPoseObservationJointName
	// RightBackElbow: A joint name that represents the back of the right elbow.
	RightBackElbow VNAnimalBodyPoseObservationJointName
	// RightBackKnee: A joint name that represents the back of the right knee.
	RightBackKnee VNAnimalBodyPoseObservationJointName
	// RightBackPaw: A joint name that represents the back of the right paw.
	RightBackPaw VNAnimalBodyPoseObservationJointName
	// RightEarBottom: A joint name that represents the bottom of the right ear.
	RightEarBottom VNAnimalBodyPoseObservationJointName
	// RightEarMiddle: A joint name that represents the middle of the right ear.
	RightEarMiddle VNAnimalBodyPoseObservationJointName
	// RightEarTop: A joint name that represents the top of the right ear.
	RightEarTop VNAnimalBodyPoseObservationJointName
	// RightEye: A joint name that represents the right eye.
	RightEye VNAnimalBodyPoseObservationJointName
	// RightFrontElbow: A joint name that represents the front of the right elbow.
	RightFrontElbow VNAnimalBodyPoseObservationJointName
	// RightFrontKnee: A joint name that represents the front of the right knee.
	RightFrontKnee VNAnimalBodyPoseObservationJointName
	// RightFrontPaw: A joint name that represents the front of the right paw.
	RightFrontPaw VNAnimalBodyPoseObservationJointName
	// TailBottom: A joint name that represents the bottom of the tail.
	TailBottom VNAnimalBodyPoseObservationJointName
	// TailMiddle: A joint name that represents the middle of the tail.
	TailMiddle VNAnimalBodyPoseObservationJointName
	// TailTop: A joint name that represents the top of the tail.
	TailTop VNAnimalBodyPoseObservationJointName
}

// VNAnimalBodyPoseObservationJointsGroupNames provides typed accessors for [VNAnimalBodyPoseObservationJointsGroupName] constants.
var VNAnimalBodyPoseObservationJointsGroupNames struct {
	// All: A group name that represents all joints.
	All VNAnimalBodyPoseObservationJointsGroupName
	// Forelegs: A group name that represents the forelegs.
	Forelegs VNAnimalBodyPoseObservationJointsGroupName
	// Head: A group name that represents the head.
	Head VNAnimalBodyPoseObservationJointsGroupName
	// Hindlegs: A group name that represents the hindlegs.
	Hindlegs VNAnimalBodyPoseObservationJointsGroupName
	// Tail: A group name that represents the tail.
	Tail VNAnimalBodyPoseObservationJointsGroupName
	// Trunk: A group name that represents the trunk.
	Trunk VNAnimalBodyPoseObservationJointsGroupName
}

// VNAnimalIdentifiers provides typed accessors for [VNAnimalIdentifier] constants.
var VNAnimalIdentifiers struct {
	// Cat: An animal identifier for cats.
	Cat VNAnimalIdentifier
	// Dog: An animal identifier for dogs.
	Dog VNAnimalIdentifier
}

// VNBarcodeSymbologys provides typed accessors for [VNBarcodeSymbology] constants.
var VNBarcodeSymbologys struct {
	// Aztec: A constant that indicates Aztec symbology.
	Aztec VNBarcodeSymbology
	// Codabar: A constant that indicates Codabar symbology.
	Codabar VNBarcodeSymbology
	// Code128: A constant that indicates Code 128 symbology.
	Code128 VNBarcodeSymbology
	// Code39: A constant that indicates Code 39 symbology.
	Code39 VNBarcodeSymbology
	// Code39Checksum: A constant that indicates Code 39 symbology with a checksum.
	Code39Checksum VNBarcodeSymbology
	// Code39FullASCII: A constant that indicates Code 39 Full ASCII symbology.
	Code39FullASCII VNBarcodeSymbology
	// Code39FullASCIIChecksum: A constant that indicates Code 39 Full ASCII symbology with a checksum.
	Code39FullASCIIChecksum VNBarcodeSymbology
	// Code93: A constant that indicates Code 93 symbology.
	Code93 VNBarcodeSymbology
	// Code93i: A constant that indicates Code 93i symbology.
	Code93i VNBarcodeSymbology
	// DataMatrix: A constant that indicates Data Matrix symbology.
	DataMatrix VNBarcodeSymbology
	// EAN13: A constant that indicates EAN-13 symbology.
	EAN13 VNBarcodeSymbology
	// EAN8: A constant that indicates EAN-8 symbology.
	EAN8 VNBarcodeSymbology
	// GS1DataBar: A constant that indicates GS1 DataBar symbology.
	GS1DataBar VNBarcodeSymbology
	// GS1DataBarExpanded: A constant that indicates GS1 DataBar Expanded symbology.
	GS1DataBarExpanded VNBarcodeSymbology
	// GS1DataBarLimited: A constant that indicates GS1 DataBar Limited symbology.
	GS1DataBarLimited VNBarcodeSymbology
	// I2of5: A constant that indicates Interleaved 2 of 5 (ITF) symbology.
	I2of5 VNBarcodeSymbology
	// I2of5Checksum: A constant that indicates Interleaved 2 of 5 (ITF) symbology with a checksum.
	I2of5Checksum VNBarcodeSymbology
	// ITF14: A constant that indicates ITF-14 symbology.
	ITF14 VNBarcodeSymbology
	// MSIPlessey: A constant that indicates Modified Plessey symbology.
	MSIPlessey VNBarcodeSymbology
	// MicroPDF417: A constant that indicates MicroPDF417 symbology.
	MicroPDF417 VNBarcodeSymbology
	// MicroQR: A constant that indicates MicroQR symbology.
	MicroQR VNBarcodeSymbology
	// PDF417: A constant that indicates PDF417 symbology.
	PDF417 VNBarcodeSymbology
	// QR: A constant that indicates Quick Response (QR) symbology.
	QR VNBarcodeSymbology
	// UPCE: A constant that indicates UPC-E symbology.
	UPCE VNBarcodeSymbology
}

// VNComputeStages provides typed accessors for [VNComputeStage] constants.
var VNComputeStages struct {
	// Main: A stage that represents where the system performs the main functionality.
	Main VNComputeStage
	// PostProcessing: A stage that represents where the system performs additional analysis from the main compute stage.
	PostProcessing VNComputeStage
}

// VNHumanBodyPose3DObservationJointNames provides typed accessors for [VNHumanBodyPose3DObservationJointName] constants.
var VNHumanBodyPose3DObservationJointNames struct {
	// CenterHead: A joint name that represents the center of the head.
	CenterHead VNHumanBodyPose3DObservationJointName
	// CenterShoulder: A joint name that represents the point between the shoulders.
	CenterShoulder VNHumanBodyPose3DObservationJointName
	// LeftAnkle: A joint name that represents the left ankle.
	LeftAnkle VNHumanBodyPose3DObservationJointName
	// LeftElbow: A joint name that represents the left elbow.
	LeftElbow VNHumanBodyPose3DObservationJointName
	// LeftHip: A joint name that represents the left hip.
	LeftHip VNHumanBodyPose3DObservationJointName
	// LeftKnee: A joint name that represents the left knee.
	LeftKnee VNHumanBodyPose3DObservationJointName
	// LeftShoulder: A joint name that represents the left shoulder.
	LeftShoulder VNHumanBodyPose3DObservationJointName
	// LeftWrist: A joint name that represents the left wrist.
	LeftWrist VNHumanBodyPose3DObservationJointName
	// RightAnkle: A joint name that represents the right ankle.
	RightAnkle VNHumanBodyPose3DObservationJointName
	// RightElbow: A joint name that represents the right elbow.
	RightElbow VNHumanBodyPose3DObservationJointName
	// RightHip: A joint name that represents the right hip.
	RightHip VNHumanBodyPose3DObservationJointName
	// RightKnee: A joint name that represents the right knee.
	RightKnee VNHumanBodyPose3DObservationJointName
	// RightShoulder: A joint name that represents the right shoulder.
	RightShoulder VNHumanBodyPose3DObservationJointName
	// RightWrist: A joint name that represents the right wrist.
	RightWrist VNHumanBodyPose3DObservationJointName
	// Root: A joint name that represents the point between the left hip and right hip.
	Root VNHumanBodyPose3DObservationJointName
	// Spine: A joint name that represents the spine.
	Spine VNHumanBodyPose3DObservationJointName
	// TopHead: A joint name that represents the top of the head.
	TopHead VNHumanBodyPose3DObservationJointName
}

// VNHumanBodyPose3DObservationJointsGroupNames provides typed accessors for [VNHumanBodyPose3DObservationJointsGroupName] constants.
var VNHumanBodyPose3DObservationJointsGroupNames struct {
	// All: A group name that represents all joints.
	All VNHumanBodyPose3DObservationJointsGroupName
	// Head: A group name that represents the head joints.
	Head VNHumanBodyPose3DObservationJointsGroupName
	// LeftArm: A group name that represents the left arm joints.
	LeftArm VNHumanBodyPose3DObservationJointsGroupName
	// LeftLeg: A group name that represents the left leg joints.
	LeftLeg VNHumanBodyPose3DObservationJointsGroupName
	// RightArm: A group name that represents the right arm joints.
	RightArm VNHumanBodyPose3DObservationJointsGroupName
	// RightLeg: A group name that represents the right leg joints.
	RightLeg VNHumanBodyPose3DObservationJointsGroupName
	// Torso: A group name that represents the torso joints.
	Torso VNHumanBodyPose3DObservationJointsGroupName
}

// VNHumanBodyPoseObservationJointNames provides typed accessors for [VNHumanBodyPoseObservationJointName] constants.
var VNHumanBodyPoseObservationJointNames struct {
	// LeftAnkle: The left ankle.
	LeftAnkle VNHumanBodyPoseObservationJointName
	// LeftEar: The left ear.
	LeftEar VNHumanBodyPoseObservationJointName
	// LeftElbow: The left elbow.
	LeftElbow VNHumanBodyPoseObservationJointName
	// LeftEye: The left eye.
	LeftEye VNHumanBodyPoseObservationJointName
	// LeftHip: The left hip.
	LeftHip VNHumanBodyPoseObservationJointName
	// LeftKnee: The left knee.
	LeftKnee VNHumanBodyPoseObservationJointName
	// LeftShoulder: The left shoulder.
	LeftShoulder VNHumanBodyPoseObservationJointName
	// LeftWrist: The left wrist.
	LeftWrist VNHumanBodyPoseObservationJointName
	// Neck: The neck.
	Neck VNHumanBodyPoseObservationJointName
	// Nose: The nose.
	Nose VNHumanBodyPoseObservationJointName
	// RightAnkle: The right ankle.
	RightAnkle VNHumanBodyPoseObservationJointName
	// RightEar: The right ear.
	RightEar VNHumanBodyPoseObservationJointName
	// RightElbow: The right elbow.
	RightElbow VNHumanBodyPoseObservationJointName
	// RightEye: The right eye.
	RightEye VNHumanBodyPoseObservationJointName
	// RightHip: The right hip.
	RightHip VNHumanBodyPoseObservationJointName
	// RightKnee: The right knee.
	RightKnee VNHumanBodyPoseObservationJointName
	// RightShoulder: The right shoulder.
	RightShoulder VNHumanBodyPoseObservationJointName
	// RightWrist: The right wrist.
	RightWrist VNHumanBodyPoseObservationJointName
	// Root: The root (waist).
	Root VNHumanBodyPoseObservationJointName
}

// VNHumanBodyPoseObservationJointsGroupNames provides typed accessors for [VNHumanBodyPoseObservationJointsGroupName] constants.
var VNHumanBodyPoseObservationJointsGroupNames struct {
	// All: All body point groups.
	All VNHumanBodyPoseObservationJointsGroupName
	// Face: The face.
	Face VNHumanBodyPoseObservationJointsGroupName
	// LeftArm: The left arm.
	LeftArm VNHumanBodyPoseObservationJointsGroupName
	// LeftLeg: The left leg.
	LeftLeg VNHumanBodyPoseObservationJointsGroupName
	// RightArm: The right arm.
	RightArm VNHumanBodyPoseObservationJointsGroupName
	// RightLeg: The right leg.
	RightLeg VNHumanBodyPoseObservationJointsGroupName
	// Torso: The torso.
	Torso VNHumanBodyPoseObservationJointsGroupName
}

// VNHumanHandPoseObservationJointNames provides typed accessors for [VNHumanHandPoseObservationJointName] constants.
var VNHumanHandPoseObservationJointNames struct {
	// IndexDIP: The index finger’s distal interphalangeal (DIP) joint.
	IndexDIP VNHumanHandPoseObservationJointName
	// IndexMCP: The index finger’s metacarpophalangeal (MCP) joint.
	IndexMCP VNHumanHandPoseObservationJointName
	// IndexPIP: The index finger’s proximal interphalangeal (PIP) joint.
	IndexPIP VNHumanHandPoseObservationJointName
	// IndexTip: The tip of the index finger.
	IndexTip VNHumanHandPoseObservationJointName
	// LittleDIP: The little finger’s distal interphalangeal (DIP) joint.
	LittleDIP VNHumanHandPoseObservationJointName
	// LittleMCP: The little finger’s metacarpophalangeal (MCP) joint.
	LittleMCP VNHumanHandPoseObservationJointName
	// LittlePIP: The little finger’s proximal interphalangeal (PIP) joint.
	LittlePIP VNHumanHandPoseObservationJointName
	// LittleTip: The tip of the little finger.
	LittleTip VNHumanHandPoseObservationJointName
	// MiddleDIP: The middle finger’s distal interphalangeal (DIP) joint.
	MiddleDIP VNHumanHandPoseObservationJointName
	// MiddleMCP: The middle finger’s metacarpophalangeal (MCP) joint.
	MiddleMCP VNHumanHandPoseObservationJointName
	// MiddlePIP: The middle finger’s proximal interphalangeal (PIP) joint.
	MiddlePIP VNHumanHandPoseObservationJointName
	// MiddleTip: The tip of the middle finger.
	MiddleTip VNHumanHandPoseObservationJointName
	// RingDIP: The ring finger’s distal interphalangeal (DIP) joint.
	RingDIP VNHumanHandPoseObservationJointName
	// RingMCP: The ring finger’s metacarpophalangeal (MCP) joint.
	RingMCP VNHumanHandPoseObservationJointName
	// RingPIP: The ring finger’s proximal interphalangeal (PIP) joint.
	RingPIP VNHumanHandPoseObservationJointName
	// RingTip: The tip of the ring finger.
	RingTip VNHumanHandPoseObservationJointName
	// ThumbCMC: The thumb’s carpometacarpal (CMC) joint.
	ThumbCMC VNHumanHandPoseObservationJointName
	// ThumbIP: The thumb’s interphalangeal (IP) joint.
	ThumbIP VNHumanHandPoseObservationJointName
	// ThumbMP: The thumb’s metacarpophalangeal (MP) joint.
	ThumbMP VNHumanHandPoseObservationJointName
	// ThumbTip: The tip of the thumb.
	ThumbTip VNHumanHandPoseObservationJointName
	// Wrist: The wrist.
	Wrist VNHumanHandPoseObservationJointName
}

// VNHumanHandPoseObservationJointsGroupNames provides typed accessors for [VNHumanHandPoseObservationJointsGroupName] constants.
var VNHumanHandPoseObservationJointsGroupNames struct {
	// All: All hand group names.
	All VNHumanHandPoseObservationJointsGroupName
	// IndexFinger: The index finger.
	IndexFinger VNHumanHandPoseObservationJointsGroupName
	// LittleFinger: The little finger.
	LittleFinger VNHumanHandPoseObservationJointsGroupName
	// MiddleFinger: The middle finger.
	MiddleFinger VNHumanHandPoseObservationJointsGroupName
	// RingFinger: The ring finger.
	RingFinger VNHumanHandPoseObservationJointsGroupName
	// Thumb: The thumb.
	Thumb VNHumanHandPoseObservationJointsGroupName
}

// VNImageOptions provides typed accessors for [VNImageOption] constants.
var VNImageOptions struct {
	// CIContext: An option key to specify the context to use in the handler’s Core Image operations.
	CIContext VNImageOption
	// CameraIntrinsics: An option to specify the camera intrinstics.
	CameraIntrinsics VNImageOption
	// Properties: The dictionary from the image source that contains the metadata for algorithms like horizon detection.
	Properties VNImageOption
}

// VNVideoProcessingOptions provides typed accessors for [VNVideoProcessingOption] constants.
var VNVideoProcessingOptions struct {
	// FrameCadence: A value that indicates the video frame cadence at which to perform the video processing.
	FrameCadence VNVideoProcessingOption
	// TimeInterval: A value that indicates that the video processor should perform a request every n-seconds.
	TimeInterval VNVideoProcessingOption
}
