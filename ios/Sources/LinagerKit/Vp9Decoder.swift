import CoreMedia
import CoreVideo
import Foundation
import VideoToolbox

/// The VP9 stream of the Assistant, decoded by the system (VideoToolbox). The system hands out its VP9 decoder from iOS 26.2 and only where
/// the hardware has one; a phone without it asks the server for tiles. Used by one task at a time.
public final class Vp9Decoder: @unchecked Sendable {
    /// Whether this phone can show VP9. Asked once: the registration of the decoder is for the whole application.
    public static let supported: Bool = {
        if #available(iOS 26.2, macOS 11.0, *) {
            VTRegisterSupplementalVideoDecoderIfAvailable(kCMVideoCodecType_VP9)
        } else {
            return false
        }
        return VTIsHardwareDecodeSupported(kCMVideoCodecType_VP9)
    }()

    private var session: VTDecompressionSession?
    private var format: CMVideoFormatDescription?
    private var width = 0
    private var height = 0

    public init() {}

    deinit { close() }

    public func close() {
        if let session { VTDecompressionSessionInvalidate(session) }
        session = nil
        format = nil
        width = 0
        height = 0
    }

    /// Decodes one frame into a BGRA picture; nil when it cannot (the caller then asks for a key frame). A frame that is not a key frame
    /// needs the ones before it, so nothing is decoded until a key frame of this size has come.
    public func decode(_ frame: Data, width w: Int, height h: Int, key: Bool) -> CVPixelBuffer? {
        if session == nil || w != width || h != height {
            guard key, open(width: w, height: h) else { return nil }
        }
        guard let session, let format, !frame.isEmpty else { return nil }
        var block: CMBlockBuffer?
        guard CMBlockBufferCreateWithMemoryBlock(allocator: kCFAllocatorDefault, memoryBlock: nil, blockLength: frame.count, blockAllocator: kCFAllocatorDefault,
                                                 customBlockSource: nil, offsetToData: 0, dataLength: frame.count, flags: 0, blockBufferOut: &block) == kCMBlockBufferNoErr,
            let block,
            frame.withUnsafeBytes({ CMBlockBufferReplaceDataBytes(with: $0.baseAddress!, blockBuffer: block, offsetIntoDestination: 0, dataLength: frame.count) }) == kCMBlockBufferNoErr
        else { return nil }
        var sample: CMSampleBuffer?
        var size = frame.count
        guard CMSampleBufferCreateReady(allocator: kCFAllocatorDefault, dataBuffer: block, formatDescription: format, sampleCount: 1, sampleTimingEntryCount: 0,
                                        sampleTimingArray: nil, sampleSizeEntryCount: 1, sampleSizeArray: &size, sampleBufferOut: &sample) == noErr,
            let sample
        else { return nil }
        var out: CVPixelBuffer?
        // without the asynchronous flag the handler has run when the call returns
        let status = VTDecompressionSessionDecodeFrame(session, sampleBuffer: sample, flags: [], infoFlagsOut: nil) { result, _, image, _, _ in
            if result == noErr { out = image }
        }
        if status != noErr {
            close()
            return nil
        }
        return out
    }

    private func open(width w: Int, height h: Int) -> Bool {
        close()
        guard Self.supported, w > 0, h > 0 else { return false }
        // the "vpcC" box: profile 0, level by size, 8 bits 4:2:0, studio range, BT.709
        let level: UInt8 = w * h > 2_228_224 ? 51 : 40
        let vpcc = Data([1, 0, 0, 0, 0, level, 0x82, 1, 1, 1, 0, 0])
        let extensions: [CFString: Any] = [
            kCMFormatDescriptionExtension_SampleDescriptionExtensionAtoms: ["vpcC": vpcc],
            kCMFormatDescriptionExtension_ColorPrimaries: kCMFormatDescriptionColorPrimaries_ITU_R_709_2,
            kCMFormatDescriptionExtension_TransferFunction: kCMFormatDescriptionTransferFunction_ITU_R_709_2,
            kCMFormatDescriptionExtension_YCbCrMatrix: kCMFormatDescriptionYCbCrMatrix_ITU_R_709_2,
        ]
        var description: CMVideoFormatDescription?
        guard CMVideoFormatDescriptionCreate(allocator: kCFAllocatorDefault, codecType: kCMVideoCodecType_VP9, width: Int32(w), height: Int32(h),
                                             extensions: extensions as CFDictionary, formatDescriptionOut: &description) == noErr,
            let description
        else { return false }
        let attributes: [CFString: Any] = [kCVPixelBufferPixelFormatTypeKey: kCVPixelFormatType_32BGRA]
        var created: VTDecompressionSession?
        guard VTDecompressionSessionCreate(allocator: kCFAllocatorDefault, formatDescription: description, decoderSpecification: nil,
                                           imageBufferAttributes: attributes as CFDictionary, outputCallback: nil, decompressionSessionOut: &created) == noErr,
            let created
        else { return false }
        VTSessionSetProperty(created, key: kVTDecompressionPropertyKey_RealTime, value: kCFBooleanTrue)
        session = created
        format = description
        width = w
        height = h
        return true
    }
}
