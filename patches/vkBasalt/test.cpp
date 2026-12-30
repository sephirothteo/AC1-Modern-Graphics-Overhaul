#include "logical_device.hpp"
#include <cassert>
#include <unordered_map>
#include <memory>
#include <cstdio>
namespace vkBasalt
{
    extern std::unordered_map<void*, std::shared_ptr<LogicalDevice>> deviceMap;
    VkResult VKAPI_CALL vkBasalt_CreateImage(VkDevice, const VkImageCreateInfo*, const VkAllocationCallbacks*, VkImage*);
    VkResult VKAPI_CALL vkBasalt_BindImageMemory(VkDevice, VkImage, VkDeviceMemory, VkDeviceSize);
    void VKAPI_CALL vkBasalt_DestroyImage(VkDevice, VkImage, const VkAllocationCallbacks*);
}
using namespace vkBasalt;
static uintptr_t nextImage = 0;
static std::unordered_map<VkImageView, VkImage> views;
static std::unordered_map<VkImage, VkFormat> formats;
static bool failCreate, failBind, failView;
int main()
{
    void* key = &key;
    VkDevice handle = reinterpret_cast<VkDevice>(&key);
    auto d = std::make_shared<LogicalDevice>();
    deviceMap[key] = d;
    d->device = handle;
    auto& vkd = d->vkd;
    vkd.CreateImage = [](VkDevice, const VkImageCreateInfo* info, const VkAllocationCallbacks*, VkImage* image) {
        if (failCreate) return VK_ERROR_OUT_OF_DEVICE_MEMORY;
        *image = reinterpret_cast<VkImage>(++nextImage);
        formats[*image] = info->format;
        return VK_SUCCESS;
    };
    vkd.BindImageMemory = [](VkDevice, VkImage, VkDeviceMemory, VkDeviceSize) {
        return failBind ? VK_ERROR_OUT_OF_DEVICE_MEMORY : VK_SUCCESS;
    };
    vkd.CreateImageView = [](VkDevice, const VkImageViewCreateInfo* info, const VkAllocationCallbacks*, VkImageView* view) {
        assert(formats.at(info->image) == info->format);
        assert(info->subresourceRange.aspectMask == VK_IMAGE_ASPECT_DEPTH_BIT);
        *view = reinterpret_cast<VkImageView>(++nextImage);
        if (failView) return VK_ERROR_OUT_OF_DEVICE_MEMORY;
        views.emplace(*view, info->image);
        return VK_SUCCESS;
    };
    vkd.DestroyImageView = [](VkDevice, VkImageView view, const VkAllocationCallbacks*) {
        assert(views.erase(view) == 1);
    };
    vkd.DestroyImage = [](VkDevice, VkImage image, const VkAllocationCallbacks*) {
        for (auto v : views) assert(v.second != image);
        assert(formats.erase(image) == 1);
    };
    auto make = [&](VkFormat format) {
        VkImageCreateInfo info{};
        info.sType = VK_STRUCTURE_TYPE_IMAGE_CREATE_INFO;
        info.usage = (format == VK_FORMAT_R8G8B8A8_UNORM) ? VK_IMAGE_USAGE_COLOR_ATTACHMENT_BIT : VK_IMAGE_USAGE_DEPTH_STENCIL_ATTACHMENT_BIT;
        info.format = format;
        info.samples = VK_SAMPLE_COUNT_1_BIT;
        VkImage image = VK_NULL_HANDLE;
        assert(vkBasalt_CreateImage(handle, &info, nullptr, &image) == (failCreate ? VK_ERROR_OUT_OF_DEVICE_MEMORY : VK_SUCCESS));
        return image;
    };
    auto bind = [&](VkImage image) {
        assert(vkBasalt_BindImageMemory(handle, image, VK_NULL_HANDLE, 0) == (failBind ? VK_ERROR_OUT_OF_DEVICE_MEMORY : VK_SUCCESS));
    };
    auto drop = [&](VkImage image) { vkBasalt_DestroyImage(handle, image, nullptr); };
    auto check = [&](VkImage image) {
        const auto depth = d->activeDepthImage();
        assert(depth.image == image);
        assert(depth.format == (image ? formats.at(image) : VK_FORMAT_UNDEFINED));
        if (image) assert(views.at(depth.view) == image);
        else assert(!depth.view);
        assert(d->depthImages.size() == views.size());
    };
    failCreate = true;
    make(VK_FORMAT_D32_SFLOAT);
    failCreate = false;
    assert(d->pendingDepthImages.empty());
    drop(make(VK_FORMAT_D32_SFLOAT));
    check(nullptr);
    for (int pass = 0; pass < 4; ++pass) {
        auto a = make(VK_FORMAT_D32_SFLOAT);
        auto b = make(VK_FORMAT_D16_UNORM);
        auto c = make(VK_FORMAT_D32_SFLOAT);
        auto d2 = make(VK_FORMAT_R8G8B8A8_UNORM);
        if (pass & 1) std::swap(a, b);
        bind(a); check(a);
        bind(d2); drop(d2); check(a);
        drop(c); check(a);
        bind(b); check(a);
        if (pass & 2) {
            drop(b); check(a); drop(a);
        } else {
            drop(a); check(b); drop(b);
        }
        check(nullptr);
    }
    auto e = make(VK_FORMAT_D16_UNORM);
    failBind = true;
    bind(e); check(nullptr);
    failBind = false;
    drop(e);
    auto f = make(VK_FORMAT_D16_UNORM);
    failView = true;
    bind(f); check(nullptr); drop(f);
    assert(d->pendingDepthImages.empty() && formats.empty() && views.empty());
    puts("PASS: creation, bind order, release order, pending, color, failed create/bind/view, final state");
}
